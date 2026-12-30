package pkg

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"planet/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	accessTokenSecret []byte
	tempTokenSecret   []byte
)

type TokenClaims struct {
	UserID   string `json:"userid"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// temp_token에 담을 claims
type TempTokenClaims struct {
	Provider   string `json:"provider"`
	ProviderID string `json:"provider_id"`
	jwt.RegisteredClaims
}

func InitToken(cfg *config.Config) {
	accessTokenSecret = []byte(cfg.Token.AccessTokenSecret)
	tempTokenSecret = []byte(cfg.Token.TempTokenSecret)
}

// AccessTokenTTL은 로그아웃·정지·탈퇴가 늦어도 언제까지 반영되는지를 정한다.
// 이미 발급한 access token은 취소할 수 없으므로 짧게 둔다.
const AccessTokenTTL = 15 * time.Minute

func GenerateAccessToken(userid, username string) (string, error) {
	claims := TokenClaims{
		UserID:   userid,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(accessTokenSecret)
}

// GenerateRefreshToken은 추측할 수 없는 임의의 값을 만든다. 유효한지는 DB의 세션으로 확인한다.
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// temp_token 생성
func GenerateTempToken(provider, providerID string) (string, error) {
	claims := TempTokenClaims{
		Provider:   provider,
		ProviderID: providerID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)), // 10분
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tempTokenSecret)
}

// parse 공통 함수
func parseToken(tokenString string, secret []byte, claims jwt.Claims) error {
	t, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil {
		return err
	}
	if !t.Valid {
		return errors.New("invalid token")
	}
	return nil
}

// Access Token 파싱 → 미들웨어에서 사용
func ParseAccessToken(tokenString string) (*TokenClaims, error) {
	claims := &TokenClaims{}
	if err := parseToken(tokenString, accessTokenSecret, claims); err != nil {
		return nil, err
	}
	return claims, nil
}

// Temp Token 파싱 → OAuth 회원가입 시 사용
func ParseTempToken(tokenString string) (*TempTokenClaims, error) {
	claims := &TempTokenClaims{}
	if err := parseToken(tokenString, tempTokenSecret, claims); err != nil {
		return nil, err
	}
	return claims, nil
}
