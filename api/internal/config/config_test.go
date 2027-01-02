package config

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestValidateProduction(t *testing.T) {
	valid := func() *Config {
		return &Config{
			App:   AppConfig{InternalAPIKey: strings.Repeat("a", 64)},
			DB:    DBConfig{Host: "db.example.com", SSLMode: "verify-full"},
			Token: TokenConfig{AccessTokenSecret: strings.Repeat("b", 64), TempTokenSecret: strings.Repeat("c", 64)},
		}
	}
	for name, c := range map[string]struct {
		change func(*Config)
		want   string // 오류에 들어 있어야 할 말. 비어 있으면 통과해야 한다
	}{
		"올바른 설정":            {func(*Config) {}, ""},
		"DB 평문 연결":          {func(c *Config) { c.DB.SSLMode = "disable" }, "DB_SSLMODE"},
		"DB 평문으로 되돌아갈 수 있음": {func(c *Config) { c.DB.SSLMode = "prefer" }, "DB_SSLMODE"},
		"같은 서버의 소켓":         {func(c *Config) { c.DB.Host, c.DB.SSLMode = "/cloudsql/x", "disable" }, ""},
		"API 키 없음":          {func(c *Config) { c.App.InternalAPIKey = "" }, "INTERNAL_API_KEY"},
		"짧은 비밀 값":           {func(c *Config) { c.Token.AccessTokenSecret = "short" }, "ACCESS_TOKEN_SECRET"},
		"같은 비밀 값":           {func(c *Config) { c.Token.TempTokenSecret = c.Token.AccessTokenSecret }, "must differ"},
		"개발용 로그인":           {func(c *Config) { c.App.PasswordLogin = true }, "PASSWORD_LOGIN"},
		"테스트 데이터":           {func(c *Config) { c.App.TestData = true }, "TEST_DATA"},
		"사진을 서버 디스크에 저장":    {func(c *Config) { c.App.ProfileImageUpload = true }, "PROFILE_IMAGE_UPLOAD"},
	} {
		cfg := valid()
		c.change(cfg)
		err := cfg.validateProduction()
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestDSNKeepsSpecialCharacters(t *testing.T) {
	for _, password := range []string{"", "plain", "a b", `it's`, `back\slash`, "x sslmode=disable"} {
		dsn := DBConfig{Host: "localhost", Port: "5432", User: "u", Password: password, Name: "db", SSLMode: "require"}.DSN()
		got, err := pgx.ParseConfig(dsn)
		if err != nil {
			t.Errorf("%q: %v", password, err)
			continue
		}
		if got.Password != password || got.Database != "db" || got.TLSConfig == nil {
			t.Errorf("%q: password = %q, database = %q, tls = %v", password, got.Password, got.Database, got.TLSConfig != nil)
		}
	}
}
