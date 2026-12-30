// Package oauth는 OAuth 인가 코드(code)를 제공자에게 직접 확인해 사용자 고유 ID를 얻는다.
//
// 클라이언트가 보낸 provider_id를 그대로 믿으면 누구나 남의 ID로 로그인할 수 있다.
// 그래서 ID는 요청으로 받지 않고, 반드시 이 패키지가 제공자 응답에서 꺼낸 값만 쓴다.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	ProviderKakao = "kakao"
	ProviderNaver = "naver"

	requestTimeout  = 5 * time.Second
	maxResponseSize = 1 << 20 // 1MB
)

var (
	ErrUnsupportedProvider = errors.New("unsupported oauth provider")
	ErrNotConfigured       = errors.New("oauth provider is not configured")
)

// Verifier는 인가 코드를 검증하고 제공자의 사용자 고유 ID를 반환한다.
type Verifier interface {
	Verify(ctx context.Context, provider, code, state string) (providerID string, err error)
}

// Credentials는 제공자 하나의 앱 설정이다. RedirectURI는 카카오만 토큰 교환에 사용한다.
type Credentials struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type provider struct {
	creds    Credentials
	tokenURL string
	userURL  string
	// addParams는 제공자마다 다른 토큰 교환 파라미터를 채운다.
	addParams func(form url.Values, state string)
	parseID   func([]byte) (string, error)
}

type verifier struct {
	client    *http.Client
	providers map[string]provider
}

func NewVerifier(kakao, naver Credentials) Verifier {
	return &verifier{
		client: &http.Client{Timeout: requestTimeout},
		providers: map[string]provider{
			ProviderKakao: {
				creds:    kakao,
				tokenURL: "https://kauth.kakao.com/oauth/token",
				userURL:  "https://kapi.kakao.com/v2/user/me",
				addParams: func(form url.Values, _ string) {
					form.Set("redirect_uri", kakao.RedirectURI)
				},
				parseID: parseKakaoID,
			},
			ProviderNaver: {
				creds:    naver,
				tokenURL: "https://nid.naver.com/oauth2.0/token",
				userURL:  "https://openapi.naver.com/v1/nid/me",
				addParams: func(form url.Values, state string) {
					form.Set("state", state)
				},
				parseID: parseNaverID,
			},
		},
	}
}

func (v *verifier) Verify(ctx context.Context, name, code, state string) (string, error) {
	p, ok := v.providers[name]
	if !ok {
		return "", ErrUnsupportedProvider
	}
	if p.creds.ClientID == "" || p.creds.ClientSecret == "" {
		return "", fmt.Errorf("%w: %s", ErrNotConfigured, name)
	}

	token, err := v.exchangeCode(ctx, p, code, state)
	if err != nil {
		return "", fmt.Errorf("%s token exchange: %w", name, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.userURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	body, err := v.do(req)
	if err != nil {
		return "", fmt.Errorf("%s user info: %w", name, err)
	}
	id, err := p.parseID(body)
	if err != nil {
		return "", fmt.Errorf("%s user info: %w", name, err)
	}
	return id, nil
}

func (v *verifier) exchangeCode(ctx context.Context, p provider, code, state string) (string, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {p.creds.ClientID},
		"client_secret": {p.creds.ClientSecret},
		"code":          {code},
	}
	p.addParams(form, state)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	body, err := v.do(req)
	if err != nil {
		return "", err
	}

	// 네이버는 실패해도 200과 함께 error 필드를 줄 수 있어 access_token 유무로 판단한다.
	var res struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", errors.New("invalid token response")
	}
	if res.AccessToken == "" {
		return "", fmt.Errorf("no access token (error=%q)", res.Error)
	}
	return res.AccessToken, nil
}

// do는 응답 본문을 반환한다. 토큰 등이 로그에 남지 않도록 오류에는 상태 코드만 담는다.
func (v *verifier) do(req *http.Request) ([]byte, error) {
	res, err := v.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", res.StatusCode)
	}
	return body, nil
}

func parseKakaoID(body []byte) (string, error) {
	// 큰 정수가 float64로 바뀌며 값이 달라지지 않도록 json.Number로 받는다.
	var res struct {
		ID json.Number `json:"id"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", errors.New("invalid user response")
	}
	if res.ID == "" || res.ID == "0" {
		return "", errors.New("missing user id")
	}
	return res.ID.String(), nil
}

func parseNaverID(body []byte) (string, error) {
	var res struct {
		Response struct {
			ID string `json:"id"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", errors.New("invalid user response")
	}
	if res.Response.ID == "" {
		return "", errors.New("missing user id")
	}
	return res.Response.ID, nil
}
