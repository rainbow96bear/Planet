package webpush

import (
	"context"
	"crypto/ecdh"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// 비밀이 아니라 RFC 8291 문서에 공개된 예제 값이다.
const (
	receiverPublic = "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	receiverAuth   = "BTBZMqHH6r4Tts7J_aSIgg" // gitleaks:allow
)

func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := decode(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RFC 8291 5절의 예제와 결과가 한 글자도 다르지 않아야 한다.
func TestEncryptMatchesRFC8291(t *testing.T) {
	receiver, auth, err := Subscription{P256dh: receiverPublic, Auth: receiverAuth}.keys()
	if err != nil {
		t.Fatal(err)
	}
	sender, err := ecdh.P256().NewPrivateKey(mustDecode(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := encrypt([]byte("When I grow up, I want to be a watermelon"), receiver, auth, sender, mustDecode(t, "DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if encode(got) != want {
		t.Errorf("got  %s\nwant %s", encode(got), want)
	}
}

func TestValidate(t *testing.T) {
	for endpoint, ok := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":             true,
		"https://web.push.apple.com/abc":                      true,
		"https://updates.push.services.mozilla.com/wpush/abc": true,
		"https://wns2-par02p.notify.windows.com/w/?token=abc": true,
		"http://fcm.googleapis.com/fcm/send/abc":              false,
		"https://fcm.googleapis.com:8080/abc":                 false,
		"https://fcm.googleapis.com@127.0.0.1/abc":            false,
		"https://fcm.googleapis.com.evil.example/abc":         false,
		"https://evilpush.apple.com/abc":                      false,
		"https://127.0.0.1/abc":                               false,
		"https://metadata.google.internal/":                   false,
		"":                                                    false,
	} {
		err := Subscription{Endpoint: endpoint, P256dh: receiverPublic, Auth: receiverAuth}.Validate()
		if (err == nil) != ok {
			t.Errorf("%q: err = %v, want ok = %v", endpoint, err, ok)
		}
	}
	if (Subscription{Endpoint: "https://web.push.apple.com/a", P256dh: "AAAA", Auth: receiverAuth}).Validate() == nil {
		t.Error("invalid key accepted")
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSend(t *testing.T) {
	c, err := New(strings.Repeat("1f", 32), "mailto:test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	status := http.StatusCreated
	var got *http.Request
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		got = r
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	sub := Subscription{Endpoint: "https://web.push.apple.com/abc", P256dh: receiverPublic, Auth: receiverAuth}

	if err := c.Send(context.Background(), sub, []byte("hi"), Options{TTL: time.Hour, Urgent: true}); err != nil {
		t.Fatal(err)
	}
	if got.Header.Get("TTL") != "3600" || got.Header.Get("Urgency") != "high" || got.Header.Get("Content-Encoding") != "aes128gcm" {
		t.Errorf("headers = %v", got.Header)
	}
	// 서명은 공개한 키로 검증돼야 한다.
	token, k, _ := strings.Cut(strings.TrimPrefix(got.Header.Get("Authorization"), "vapid t="), ", k=")
	if k != c.PublicKey() {
		t.Errorf("k = %s", k)
	}
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return &c.key.PublicKey, nil }); err != nil {
		t.Fatal(err)
	}
	if claims["aud"] != "https://web.push.apple.com" || claims["sub"] != "mailto:test@example.com" {
		t.Errorf("claims = %v", claims)
	}

	for code, wantGone := range map[int]bool{404: true, 410: true, 302: false, 429: false, 500: false} {
		status = code
		err := c.Send(context.Background(), sub, []byte("hi"), Options{})
		if err == nil || errors.Is(err, ErrGone) != wantGone {
			t.Errorf("%d: err = %v", code, err)
		}
	}
}

func TestNewRejectsBadConfig(t *testing.T) {
	good := strings.Repeat("1f", 32)
	for _, c := range [][2]string{{"", "mailto:a@example.com"}, {"abcd", "mailto:a@example.com"}, {strings.Repeat("ff", 32), "mailto:a@example.com"}, {good, "a@example.com"}} {
		if _, err := New(c[0], c[1]); err == nil {
			t.Errorf("accepted %v", c)
		}
	}
}
