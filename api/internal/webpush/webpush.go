// Package webpush는 브라우저 푸시 서비스로 알림을 보낸다.
// 내용은 받는 브라우저만 풀 수 있게 암호화하고(RFC 8291), 보낸 서버임을 서명으로 증명한다(RFC 8292).
package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrGone은 사용자가 알림을 껐거나 브라우저가 구독을 버린 경우다. 저장한 구독을 지우면 된다.
var ErrGone = errors.New("push subscription is gone")

// Subscription은 브라우저가 만든 구독이다. 키는 base64url 문자열이다.
type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

type Options struct {
	TTL    time.Duration // 기기가 꺼져 있을 때 푸시 서비스가 보관하는 시간
	Urgent bool          // 절전 중인 기기에도 바로 전달한다
}

type Client struct {
	key     *ecdsa.PrivateKey
	public  string
	subject string
	http    *http.Client
}

// New는 32바이트 개인키(hex)와 연락처(mailto: 또는 https:)로 클라이언트를 만든다.
func New(privateKeyHex, subject string) (*Client, error) {
	raw, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return nil, errors.New("VAPID private key must be 64 hex characters")
	}
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		return nil, errors.New("VAPID private key must be 64 hex characters")
	}
	if !strings.HasPrefix(subject, "mailto:") && !strings.HasPrefix(subject, "https://") {
		return nil, errors.New("VAPID subject must start with mailto: or https://")
	}
	public := key.PublicKey().Bytes() // 0x04 || X || Y
	return &Client{
		key: &ecdsa.PrivateKey{
			PublicKey: ecdsa.PublicKey{
				Curve: elliptic.P256(),
				X:     new(big.Int).SetBytes(public[1:33]),
				Y:     new(big.Int).SetBytes(public[33:]),
			},
			D: new(big.Int).SetBytes(raw),
		},
		public:  encode(public),
		subject: subject,
		http: &http.Client{
			Timeout: 10 * time.Second,
			// 허용한 주소 밖으로 끌려가지 않도록 리다이렉트를 따르지 않는다.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// PublicKey는 브라우저가 구독할 때 쓰는 공개키다.
func (c *Client) PublicKey() string { return c.public }

// Validate는 구독이 실제 푸시 서비스의 것인지 확인한다.
// 주소는 사용자가 보내는 값이라, 확인하지 않으면 서버가 내부망 등 아무 곳에나 요청을 보내게 된다.
func (s Subscription) Validate() error {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Port() != "" || u.User != nil || !isPushService(u.Hostname()) {
		return errors.New("unknown push service")
	}
	_, _, err = s.keys()
	return err
}

func isPushService(host string) bool {
	if host == "fcm.googleapis.com" || host == "jmt17.google.com" { // Chrome, 삼성 인터넷 등
		return true
	}
	for _, suffix := range []string{
		".push.apple.com",
		".push.services.mozilla.com",
		".notify.windows.com",
	} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func (s Subscription) keys() (*ecdh.PublicKey, []byte, error) {
	raw, err := decode(s.P256dh)
	if err != nil {
		return nil, nil, errors.New("invalid p256dh key")
	}
	public, err := ecdh.P256().NewPublicKey(raw)
	if err != nil {
		return nil, nil, errors.New("invalid p256dh key")
	}
	auth, err := decode(s.Auth)
	if err != nil || len(auth) != 16 {
		return nil, nil, errors.New("invalid auth key")
	}
	return public, auth, nil
}

// Send는 payload를 암호화해 보낸다. 구독이 끝났으면 ErrGone을 반환한다.
func (c *Client) Send(ctx context.Context, sub Subscription, payload []byte, opt Options) error {
	if err := sub.Validate(); err != nil {
		return err
	}
	receiver, auth, err := sub.keys()
	if err != nil {
		return err
	}
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	body, err := encrypt(payload, receiver, auth, sender, salt)
	if err != nil {
		return err
	}
	authorization, err := c.authorization(sub.Endpoint, time.Now())
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authorization)
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", strconv.Itoa(int(opt.TTL.Seconds())))
	if opt.Urgent {
		req.Header.Set("Urgency", "high")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return ErrGone
	case res.StatusCode >= 300:
		reason, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return fmt.Errorf("push service returned %d: %s", res.StatusCode, reason)
	}
	return nil
}

func (c *Client) authorization(endpoint string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"aud": u.Scheme + "://" + u.Host,
		"exp": now.Add(12 * time.Hour).Unix(), // 최대 24시간까지 허용된다
		"sub": c.subject,
	}).SignedString(c.key)
	if err != nil {
		return "", err
	}
	return "vapid t=" + token + ", k=" + c.public, nil
}

const (
	recordSize = 4096
	maxPayload = 3000 // 푸시 서비스는 전체 4096바이트까지 받는다
)

// encrypt는 RFC 8291의 aes128gcm 본문을 만든다. sender와 salt는 메시지마다 새로 만들어야 한다.
func encrypt(payload []byte, receiver *ecdh.PublicKey, auth []byte, sender *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(payload) > maxPayload {
		return nil, errors.New("push payload too large")
	}
	shared, err := sender.ECDH(receiver)
	if err != nil {
		return nil, err
	}
	senderPublic := sender.PublicKey().Bytes()

	info := "WebPush: info\x00" + string(receiver.Bytes()) + string(senderPublic)
	ikm, err := hkdf.Key(sha256.New, shared, auth, info, 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 머리말: salt(16) || 레코드 크기(4) || 키 길이(1) || 보낸 쪽 공개키(65)
	out := append([]byte{}, salt...)
	out = binary.BigEndian.AppendUint32(out, recordSize)
	out = append(out, byte(len(senderPublic)))
	out = append(out, senderPublic...)
	// 0x02는 마지막 레코드라는 표시다.
	return gcm.Seal(out, nonce, append(append([]byte{}, payload...), 2), nil), nil
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
