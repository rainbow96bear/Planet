package service

import (
	"context"
	"errors"
	"planet/internal/errcode"
	"testing"
	"time"

	"planet/internal/config"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/pkg"
	"planet/internal/repository"
	"planet/internal/testdb"

	"gorm.io/gorm"
)

// fakeVerifier는 인가 코드를 그대로 사용자 ID로 돌려준다.
type fakeVerifier struct{}

func (fakeVerifier) Verify(_ context.Context, _, code, _ string) (string, error) { return code, nil }

func newAuthService(t *testing.T) (*gorm.DB, AuthService) {
	t.Helper()
	db := testdb.New(t)
	pkg.InitToken(&config.Config{Token: config.TokenConfig{AccessTokenSecret: "a", TempTokenSecret: "b"}})
	return db, NewAuthService(db, repository.NewUserRepository(db), nil, fakeVerifier{}, repository.NewSessionRepository(db))
}

func oauthLogin(t *testing.T, svc AuthService, id string) (*dto.OauthLoginResponse, error) {
	t.Helper()
	return svc.OauthLogin(context.Background(), &dto.OauthLoginRequest{Provider: "kakao", Code: id, State: "s"})
}

func signup(t *testing.T, svc AuthService, id, name string) (*dto.SessionTokens, error) {
	t.Helper()
	res, err := oauthLogin(t, svc, id)
	if err != nil || !res.IsNewUser || res.SessionTokens != nil {
		t.Fatalf("expected new user, got %+v, %v", res, err)
	}
	return svc.CreateOAuthUser(t.Context(), &dto.CreateOAuthUserRequest{
		Username: name, Nickname: name, AgreeTerms: true, AgreePrivacy: true, TempToken: res.TempToken,
	})
}

func TestSessions(t *testing.T) {
	db, svc := newAuthService(t)

	phone, err := signup(t, svc, "100", "user")
	if err != nil {
		t.Fatal(err)
	}
	res, err := oauthLogin(t, svc, "100")
	if err != nil || res.IsNewUser {
		t.Fatalf("login: %+v, %v", res, err)
	}
	laptop := res.SessionTokens

	alive := func(name string, tokens *dto.SessionTokens, want bool) {
		t.Helper()
		got, err := svc.Refresh(t.Context(), tokens.RefreshToken)
		if want && (err != nil || got.AccessToken == "") {
			t.Fatalf("%s: refresh failed: %v", name, err)
		}
		if !want && !errors.Is(err, errcode.SessionExpired) {
			t.Fatalf("%s: err = %v, want errcode.SessionExpired", name, err)
		}
	}
	alive("phone", phone, true)
	alive("laptop", laptop, true)
	alive("forged", &dto.SessionTokens{RefreshToken: "forged"}, false)
	alive("empty", &dto.SessionTokens{}, false)

	// DB에는 토큰 원문이 없어야 한다.
	var stored int64
	db.Model(&model.Session{}).Where("token_hash IN ?", []string{phone.RefreshToken, laptop.RefreshToken}).Count(&stored)
	if stored != 0 {
		t.Fatal("refresh token is stored in plain text")
	}

	// 로그아웃하면 그 기기만 풀린다.
	if err := svc.Logout(t.Context(), phone.RefreshToken); err != nil {
		t.Fatal(err)
	}
	alive("phone after logout", phone, false)
	alive("laptop after phone logout", laptop, true)

	// 오래 접속하지 않으면 풀리고, 접속하면 기간이 늘어난다.
	hash := pkg.HashRefreshToken(laptop.RefreshToken)
	expire := func(at time.Time) {
		t.Helper()
		if err := db.Model(&model.Session{}).Where("token_hash = ?", hash).Update("expires_at", at).Error; err != nil {
			t.Fatal(err)
		}
	}
	expire(time.Now().Add(time.Hour))
	alive("laptop near expiry", laptop, true)
	var session model.Session
	if err := db.Where("token_hash = ?", hash).First(&session).Error; err != nil || time.Until(session.ExpiresAt) < 29*24*time.Hour {
		t.Fatalf("session was not extended: %v, %v", session.ExpiresAt, err)
	}
	expire(time.Now().Add(-time.Second))
	alive("laptop expired", laptop, false)
}

func TestInactiveAccountCannotLogin(t *testing.T) {
	db, svc := newAuthService(t)
	tokens, err := signup(t, svc, "100", "user")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{model.UserStatusSuspended, model.UserStatusBanned} {
		if err := db.Model(&model.User{}).Where("username = ?", "user").Update("user_status", status).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := oauthLogin(t, svc, "100"); !errors.Is(err, errcode.AccountDisabled) {
			t.Fatalf("%s login err = %v", status, err)
		}
		if _, err := svc.Refresh(t.Context(), tokens.RefreshToken); !errors.Is(err, errcode.SessionExpired) {
			t.Fatalf("%s refresh err = %v", status, err)
		}
	}
}

func TestSocialAccountIsUnique(t *testing.T) {
	_, svc := newAuthService(t)
	first, err := oauthLogin(t, svc, "100")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signup(t, svc, "100", "user"); err != nil {
		t.Fatal(err)
	}
	// 가입 전에 받아 둔 임시 토큰으로 계정을 하나 더 만들 수 없다.
	_, err = svc.CreateOAuthUser(t.Context(), &dto.CreateOAuthUserRequest{
		Username: "second", Nickname: "second", AgreeTerms: true, AgreePrivacy: true, TempToken: first.TempToken,
	})
	if !errors.Is(err, errcode.SignupExpired) {
		t.Fatalf("err = %v", err)
	}
}

func TestPasswordLoginLimit(t *testing.T) {
	_, svc := newAuthService(t)
	if _, err := svc.CreateUser(t.Context(), &dto.CreateUserRequest{Username: "user", Nickname: "user", Password: "password1", AgreeTerms: true, AgreePrivacy: true}); err != nil {
		t.Fatal(err)
	}
	login := func(password string) error {
		_, err := svc.Login(t.Context(), &dto.LoginRequest{Username: "user", Password: password})
		return err
	}
	for range maxLoginAttempts {
		if err := login("wrong"); !errors.Is(err, errcode.BadCredentials) {
			t.Fatalf("err = %v", err)
		}
	}
	if err := login("password1"); !errors.Is(err, errcode.TooManyLogins) {
		t.Fatalf("correct password after too many attempts: err = %v", err)
	}
}
