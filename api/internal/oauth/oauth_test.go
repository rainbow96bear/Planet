package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func newTestVerifier(t *testing.T, tokenBody, userBody string, parse func([]byte) (string, error)) *verifier {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "good" || r.FormValue("client_secret") != "secret" || r.FormValue("state") != "st" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(tokenBody))
	})
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(userBody))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &verifier{client: srv.Client(), providers: map[string]provider{
		"test": {
			creds:     Credentials{ClientID: "id", ClientSecret: "secret"},
			tokenURL:  srv.URL + "/token",
			userURL:   srv.URL + "/me",
			addParams: func(form url.Values, state string) { form.Set("state", state) },
			parseID:   parse,
		},
	}}
}

func TestVerify(t *testing.T) {
	const okToken = `{"access_token":"tok"}`
	tests := []struct {
		name, token, user, code, want string
		parse                         func([]byte) (string, error)
		wantErr                       bool
	}{
		{name: "kakao", token: okToken, user: `{"id":9007199254740993}`, code: "good", parse: parseKakaoID, want: "9007199254740993"},
		{name: "naver", token: okToken, user: `{"response":{"id":"abc"}}`, code: "good", parse: parseNaverID, want: "abc"},
		{name: "wrong code", token: okToken, user: `{"id":1}`, code: "forged", parse: parseKakaoID, wantErr: true},
		{name: "200 with error", token: `{"error":"invalid_request"}`, user: `{}`, code: "good", parse: parseNaverID, wantErr: true},
		{name: "kakao without id", token: okToken, user: `{}`, code: "good", parse: parseKakaoID, wantErr: true},
		{name: "naver without id", token: okToken, user: `{}`, code: "good", parse: parseNaverID, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newTestVerifier(t, tt.token, tt.user, tt.parse).Verify(context.Background(), "test", tt.code, "st")
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %q, %v; want %q, wantErr=%v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestVerifyRejectsUnknownOrUnconfiguredProvider(t *testing.T) {
	v := NewVerifier(Credentials{}, Credentials{})
	if _, err := v.Verify(context.Background(), "local", "c", "s"); !errors.Is(err, ErrUnsupportedProvider) {
		t.Fatalf("unknown provider: %v", err)
	}
	if _, err := v.Verify(context.Background(), ProviderKakao, "c", "s"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("unconfigured provider: %v", err)
	}
}
