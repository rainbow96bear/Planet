package config

import (
	"errors"
	"strings"
)

// 32바이트를 hex로 적은 길이. README의 명령으로 만들면 64자다.
const minSecretLength = 32

// validateProduction은 로컬에서는 괜찮지만 배포하면 위험한 설정을 찾는다.
// 경고만 남기면 놓치기 쉬우므로 서버를 켜지 않는다.
func (c *Config) validateProduction() error {
	var errs []error
	check := func(ok bool, message string) {
		if !ok {
			errs = append(errs, errors.New(message))
		}
	}

	// prefer와 allow는 암호화에 실패하면 평문으로 연결한다.
	// "/"로 시작하면 같은 서버 안의 소켓이라 네트워크를 지나지 않는다.
	encrypted := c.DB.SSLMode == "require" || c.DB.SSLMode == "verify-ca" || c.DB.SSLMode == "verify-full"
	check(encrypted || strings.HasPrefix(c.DB.Host, "/"),
		"DB_SSLMODE must be verify-full, verify-ca or require in production")

	secrets := map[string]string{
		"ACCESS_TOKEN_SECRET": c.Token.AccessTokenSecret,
		"TEMP_TOKEN_SECRET":   c.Token.TempTokenSecret,
		"INTERNAL_API_KEY":    c.App.InternalAPIKey,
	}
	seen := map[string]bool{}
	for name, value := range secrets {
		check(len(value) >= minSecretLength, name+" must be at least 32 characters in production")
		check(value == "" || !seen[value], "ACCESS_TOKEN_SECRET, TEMP_TOKEN_SECRET and INTERNAL_API_KEY must differ")
		seen[value] = true
	}

	check(!c.App.PasswordLogin, "PASSWORD_LOGIN must not be enabled in production")
	check(!c.App.TestData, "TEST_DATA must not be enabled in production")
	// 배포 서버의 디스크는 다시 켜질 때 비워지고, 저장한 주소도 localhost라 사진이 보이지 않는다.
	check(!c.App.ProfileImageUpload, "PROFILE_IMAGE_UPLOAD needs external image storage, which is not supported yet")
	return errors.Join(errs...)
}
