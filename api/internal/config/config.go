package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	Token TokenConfig
	Kakao OAuthConfig
	Naver OAuthConfig
	Push  PushConfig
}

// PushConfig가 비어 있으면 서버는 뜨지만 푸시 알림을 보내지 않는다.
type PushConfig struct {
	PrivateKey string // 32바이트 hex
	Subject    string // 푸시 서비스가 문제를 알릴 연락처. mailto: 또는 https:
}

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string // 카카오만 사용
}

type AppConfig struct {
	Port string
	Env  string
	// PasswordLogin은 아이디·비밀번호 가입과 로그인을 연다. 화면에서 쓰지 않는 개발용이라 기본은 꺼짐이다.
	PasswordLogin bool
	// TestData는 켤 때마다 테스트 계정과 이번 달 일정을 채우고, 그 계정으로 비밀번호 없이 들어가게 한다.
	TestData bool
	// InternalAPIKey는 웹 서버와 API 서버만 아는 값이다. 있으면 이 값을 보낸 요청만 받는다.
	InternalAPIKey string
	// ProfileImageUpload가 꺼져 있으면 새 프로필 사진을 받지 않는다.
	// 지금은 서버 디스크에만 저장할 수 있어 배포 환경에서는 꺼 둔다.
	ProfileImageUpload bool
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type TokenConfig struct {
	AccessTokenSecret string
	TempTokenSecret   string
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Seoul",
		quoteDSN(d.Host), quoteDSN(d.Port), quoteDSN(d.User), quoteDSN(d.Password), quoteDSN(d.Name), quoteDSN(d.SSLMode),
	)
}

// quoteDSN은 비밀번호에 공백이나 따옴표가 있어도 다른 설정으로 해석되지 않게 감싼다.
func quoteDSN(v string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
}

// 로그 출력 시 패스워드 노출 방지
func (d DBConfig) String() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Name, d.SSLMode,
	)
}

func Load() (*Config, error) {
	loadDotEnv()

	var errs []error

	accessSecret, err := requiredEnv("ACCESS_TOKEN_SECRET")
	if err != nil {
		errs = append(errs, err)
	}
	tempSecret, err := requiredEnv("TEMP_TOKEN_SECRET")
	if err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	env := getEnv("APP_ENV", "development")
	cfg := &Config{
		App: AppConfig{
			Port:               getEnv("PORT", "8080"),
			Env:                env,
			PasswordLogin:      getEnv("PASSWORD_LOGIN", "false") == "true",
			TestData:           getEnv("TEST_DATA", "false") == "true",
			InternalAPIKey:     getEnv("INTERNAL_API_KEY", ""),
			ProfileImageUpload: getEnv("PROFILE_IMAGE_UPLOAD", strconv.FormatBool(env != "production")) == "true",
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "sns_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Token: TokenConfig{
			AccessTokenSecret: accessSecret,
			TempTokenSecret:   tempSecret,
		},
		// 비어 있으면 서버는 뜨지만 해당 제공자의 로그인은 거부된다.
		Kakao: OAuthConfig{
			ClientID:     getEnv("KAKAO_REST_API_KEY", ""),
			ClientSecret: getEnv("KAKAO_CLIENT_SECRET", ""),
			RedirectURI:  getEnv("KAKAO_REDIRECT_URI", ""),
		},
		Naver: OAuthConfig{
			ClientID:     getEnv("NAVER_CLIENT_ID", ""),
			ClientSecret: getEnv("NAVER_CLIENT_SECRET", ""),
		},
		Push: PushConfig{
			PrivateKey: getEnv("VAPID_PRIVATE_KEY", ""),
			Subject:    getEnv("VAPID_SUBJECT", ""),
		},
	}

	if cfg.App.Env == "production" {
		if err := cfg.validateProduction(); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// 환경별 .env 파일 로드 (.env.development, .env.production 등)
// 파일이 없으면 무시하고, production은 실제 환경변수를 사용
func loadDotEnv() {
	env := os.Getenv("APP_ENV")

	log.Printf("env : %+v", env)

	if env == "production" {
		err := godotenv.Overload("/secrets/planet")
		if err != nil {
			log.Printf("failed to load secret file: %v", err)
		}
		return
	}

	if env == "" {
		env = "develop"
	}

	envFile := fmt.Sprintf(".env.%s", env)
	if err := godotenv.Load(envFile); err != nil {
		_ = godotenv.Load(".env")
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requiredEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("required environment variable %q is not set", key)
	}
	return v, nil
}
