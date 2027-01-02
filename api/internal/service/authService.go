package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/constants"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/oauth"
	"planet/internal/pkg"
	"planet/internal/repository"
	"planet/internal/storage"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	// sessionTTL 동안 한 번도 접속하지 않으면 로그인이 풀린다. 접속하면 다시 늘어난다.
	sessionTTL = 30 * 24 * time.Hour
	// 접속할 때마다 쓰지 않도록, 늘어날 기간이 이보다 길 때만 갱신한다.
	sessionExtendStep = 24 * time.Hour

	maxLoginAttempts   = 5
	loginAttemptWindow = 15 * time.Minute
)

// AccountDisabledError는 정지된 이유를 함께 전한다. 본인 확인을 마친 뒤에만 만든다.
type AccountDisabledError struct {
	Reason string
}

func (e *AccountDisabledError) Error() string { return errcode.AccountDisabled.Error() }
func (e *AccountDisabledError) Unwrap() error { return errcode.AccountDisabled }

type AuthService interface {
	CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.CreateUserResponse, error)
	CreateOAuthUser(ctx context.Context, req *dto.CreateOAuthUserRequest) (*dto.SessionTokens, error)
	IsUsernameAvailable(ctx context.Context, req *dto.CheckUsernameRequest) (*dto.CheckUsernameResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	// LoginTestAccount는 비밀번호 없이 로컬 테스트 계정으로 들어간다. TEST_DATA를 켰을 때만 열어야 한다.
	LoginTestAccount(ctx context.Context, req *dto.TestLoginRequest) (*dto.SessionTokens, error)
	OauthLogin(context.Context, *dto.OauthLoginRequest) (*dto.OauthLoginResponse, error)
	// Refresh는 세션이 살아 있으면 새 access token을 준다.
	Refresh(ctx context.Context, refreshToken string) (*dto.SessionTokens, error)
	// Logout은 이 기기의 세션을 없앤다. 이미 없으면 아무 일도 하지 않는다.
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	db          *gorm.DB
	userRepo    repository.UserRepository
	fileStorage storage.FileStorage
	oauth       oauth.Verifier
	sessionRepo repository.SessionRepository
	attempts    *pkg.Attempts
}

func NewAuthService(db *gorm.DB, userRepo repository.UserRepository, fileStorage storage.FileStorage, oauthVerifier oauth.Verifier, sessionRepo repository.SessionRepository) AuthService {
	return &authService{
		db:          db,
		userRepo:    userRepo,
		fileStorage: fileStorage,
		oauth:       oauthVerifier,
		sessionRepo: sessionRepo,
		attempts:    pkg.NewAttempts(maxLoginAttempts, loginAttemptWindow),
	}
}

func (s *authService) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.CreateUserResponse, error) {
	if !req.AgreeTerms {
		return nil, errcode.AgreementRequired
	}

	if !req.AgreePrivacy {
		return nil, errcode.AgreementRequired
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.ErrorContext(ctx, "password hashing failed", "username", req.Username, "error", err)
		return nil, err
	}

	now := time.Now()

	user := &model.User{
		Username: req.Username,
		Nickname: req.Nickname,
		Password: string(hashed),

		Provider: "local",

		OrbitApproval: req.OrbitApproval,

		TermsVersion:   constants.CurrentTermsVersion,
		PrivacyVersion: constants.CurrentPrivacyVersion,

		TermsAgreedAt:   &now,
		PrivacyAgreedAt: &now,
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.userRepo.CreateUser(ctx, tx, user)
	}); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, errcode.NameTaken
		}
		slog.ErrorContext(ctx, "failed to create user", "username", req.Username, "error", err)
		return nil, err
	}

	slog.InfoContext(ctx, "user created", "user_id", user.ID, "username", user.Username, "provider", user.Provider)

	// 이미지 업로드는 DB 트랜잭션 밖에서 best-effort로 처리 (실패해도 가입은 유지)
	s.attachProfileImageBestEffort(ctx, user, req.ProfileImage)

	return &dto.CreateUserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) CreateOAuthUser(ctx context.Context, req *dto.CreateOAuthUserRequest) (*dto.SessionTokens, error) {
	if !req.AgreeTerms {
		return nil, errcode.AgreementRequired
	}

	if !req.AgreePrivacy {
		return nil, errcode.AgreementRequired
	}

	// DB와 무관한 순수 검증이라 트랜잭션 밖에서 먼저 처리한다.
	claims, err := pkg.ParseTempToken(req.TempToken)
	if err != nil {
		slog.WarnContext(ctx, "invalid temp token on oauth signup", "error", err)
		return nil, errcode.SignupExpired
	}

	now := time.Now()

	user := &model.User{
		Username:   req.Username,
		Nickname:   req.Nickname,
		Provider:   claims.Provider,
		ProviderID: claims.ProviderID,

		OrbitApproval: req.OrbitApproval,

		TermsVersion:   constants.CurrentTermsVersion,
		PrivacyVersion: constants.CurrentPrivacyVersion,

		TermsAgreedAt:   &now,
		PrivacyAgreedAt: &now,
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.userRepo.CreateUser(ctx, tx, user)
	}); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			// 이미 가입한 소셜 계정이면 이름을 바꿔도 소용없으므로 다시 로그인하게 한다.
			if _, err := s.userRepo.FindByProviderInfo(ctx, claims.Provider, claims.ProviderID); err == nil {
				return nil, errcode.SignupExpired
			}
			return nil, errcode.NameTaken
		}
		slog.ErrorContext(ctx, "failed to create oauth user", "username", req.Username, "provider", claims.Provider, "error", err)
		return nil, err
	}

	slog.InfoContext(ctx, "oauth user created", "user_id", user.ID, "username", user.Username, "provider", user.Provider)

	// 이미지 업로드는 DB 트랜잭션 밖에서 best-effort로 처리 (실패해도 가입은 유지)
	s.attachProfileImageBestEffort(ctx, user, req.ProfileImage)

	return s.startSession(ctx, user)
}

// attachProfileImageBestEffort는 이미지가 있으면 업로드해서 유저의 ProfileImage를 갱신한다.
// 이미지 업로드는 회원가입의 필수 조건이 아니므로, 실패해도 에러를 반환하지 않고
// 로그만 남긴다 (가입 자체를 막지 않기 위한 best-effort 정책).
func (s *authService) attachProfileImageBestEffort(ctx context.Context, user *model.User, image *storage.Image) {
	if image == nil {
		return
	}

	url, err := s.fileStorage.Upload(storage.UploadInput{
		Key:         storage.ProfileImageKey(user.ID, image.Ext),
		Reader:      image.Reader(),
		ContentType: image.ContentType,
		Size:        int64(len(image.Data)),
	})
	if err != nil {
		slog.WarnContext(ctx, "profile image upload failed", "user_id", user.ID, "error", err)
		return
	}

	if err := s.userRepo.UpdateProfileImage(ctx, s.db.WithContext(ctx), user.ID, url); err != nil {
		slog.WarnContext(ctx, "failed to save profile image url", "user_id", user.ID, "error", err)
		return
	}

	user.ProfileImage = url
	slog.InfoContext(ctx, "profile image attached", "user_id", user.ID)
}

func (s *authService) IsUsernameAvailable(ctx context.Context, req *dto.CheckUsernameRequest) (*dto.CheckUsernameResponse, error) {
	exists, err := s.userRepo.IsUsernameExists(ctx, req.Username)
	if err != nil {
		slog.ErrorContext(ctx, "username availability check failed", "username", req.Username, "error", err)
		return nil, err
	}

	return &dto.CheckUsernameResponse{
		Username:  req.Username,
		Available: !exists,
	}, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	if !s.attempts.Take(req.Username) {
		slog.WarnContext(ctx, "login blocked: too many attempts", "username", req.Username)
		return nil, errcode.TooManyLogins
	}

	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		slog.WarnContext(ctx, "login failed: user not found", "username", req.Username)
		return nil, errcode.BadCredentials
	}
	if err != nil {
		slog.ErrorContext(ctx, "login failed: user lookup", "username", req.Username, "error", err)
		return nil, err
	}

	// 비밀번호를 확인하기 전에는 계정이 정지됐는지 알려주지 않는다.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		slog.WarnContext(ctx, "login failed: invalid password", "user_id", user.ID)
		return nil, errcode.BadCredentials
	}
	s.attempts.Reset(req.Username)

	tokens, err := s.startSession(ctx, &user)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{Username: user.Username, SessionTokens: *tokens}, nil
}

func (s *authService) LoginTestAccount(ctx context.Context, req *dto.TestLoginRequest) (*dto.SessionTokens, error) {
	// 제공자까지 확인하므로 실제로 가입한 계정은 아이디를 알아도 열리지 않는다.
	user, err := s.userRepo.FindByProviderInfo(ctx, model.ProviderTest, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.BadCredentials
	}
	if err != nil {
		slog.ErrorContext(ctx, "test login failed: user lookup", "username", req.Username, "error", err)
		return nil, err
	}
	return s.startSession(ctx, user)
}

// OauthLogin은 인가 코드를 제공자에게 확인해 얻은 ID로만 사용자를 찾는다.
func (s *authService) OauthLogin(ctx context.Context, req *dto.OauthLoginRequest) (*dto.OauthLoginResponse, error) {
	providerID, err := s.oauth.Verify(ctx, req.Provider, req.Code, req.State)
	if err != nil {
		slog.WarnContext(ctx, "oauth login failed: verification", "provider", req.Provider, "error", err)
		return nil, errcode.OAuthRejected
	}

	user, err := s.userRepo.FindByProviderInfo(ctx, req.Provider, providerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		slog.InfoContext(ctx, "oauth login: new user, issuing temp token", "provider", req.Provider)

		tempToken, err := pkg.GenerateTempToken(req.Provider, providerID)
		if err != nil {
			slog.ErrorContext(ctx, "temp token generation failed", "provider", req.Provider, "error", err)
			return nil, err
		}
		return &dto.OauthLoginResponse{
			IsNewUser: true,
			TempToken: tempToken,
		}, nil
	}
	if err != nil {
		// DB 오류를 신규 유저로 오인하면 중복 계정이 만들어질 수 있다.
		slog.ErrorContext(ctx, "oauth login failed: user lookup", "provider", req.Provider, "error", err)
		return nil, err
	}

	tokens, err := s.startSession(ctx, user)
	if err != nil {
		return nil, err
	}
	return &dto.OauthLoginResponse{SessionTokens: tokens}, nil
}

// startSession은 로그인에 성공한 사용자의 세션을 만든다. 모든 로그인 방법이 여기를 거친다.
func (s *authService) startSession(ctx context.Context, user *model.User) (*dto.SessionTokens, error) {
	if user.UserStatus != model.UserStatusActive {
		slog.WarnContext(ctx, "login refused: inactive account", "user_id", user.ID, "status", user.UserStatus)
		return nil, &AccountDisabledError{Reason: user.BanReason}
	}

	refreshToken, err := pkg.GenerateRefreshToken()
	if err != nil {
		slog.ErrorContext(ctx, "refresh token generation failed", "user_id", user.ID, "error", err)
		return nil, err
	}
	now := time.Now()
	if err := s.sessionRepo.Create(ctx, &model.Session{
		UserID:    user.ID,
		TokenHash: pkg.HashRefreshToken(refreshToken),
		ExpiresAt: now.Add(sessionTTL),
	}); err != nil {
		slog.ErrorContext(ctx, "failed to create session", "user_id", user.ID, "error", err)
		return nil, err
	}

	// 아래 두 작업은 실패해도 로그인에는 영향이 없다.
	if err := s.sessionRepo.DeleteExpired(ctx, user.ID); err != nil {
		slog.WarnContext(ctx, "failed to delete expired sessions", "user_id", user.ID, "error", err)
	}
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID, now); err != nil {
		slog.WarnContext(ctx, "failed to update last login", "user_id", user.ID, "error", err)
	}

	slog.InfoContext(ctx, "login success", "user_id", user.ID, "provider", user.Provider)
	return s.issueTokens(ctx, user, refreshToken)
}

func (s *authService) issueTokens(ctx context.Context, user *model.User, refreshToken string) (*dto.SessionTokens, error) {
	accessToken, err := pkg.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		slog.ErrorContext(ctx, "access token generation failed", "user_id", user.ID, "error", err)
		return nil, err
	}
	return &dto.SessionTokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*dto.SessionTokens, error) {
	session, err := s.sessionRepo.FindActive(ctx, pkg.HashRefreshToken(refreshToken))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.SessionExpired
	}
	if err != nil {
		slog.ErrorContext(ctx, "refresh failed: session lookup", "error", err)
		return nil, err
	}

	user, err := s.userRepo.FindByUserId(ctx, session.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.SessionExpired
	}
	if err != nil {
		slog.ErrorContext(ctx, "refresh failed: user lookup", "user_id", session.UserID, "error", err)
		return nil, err
	}

	if user.UserStatus != model.UserStatusActive {
		slog.WarnContext(ctx, "refresh refused: inactive account", "user_id", user.ID, "status", user.UserStatus)
		if err := s.sessionRepo.DeleteByUser(ctx, user.ID); err != nil {
			slog.ErrorContext(ctx, "failed to delete sessions of inactive account", "user_id", user.ID, "error", err)
		}
		return nil, errcode.SessionExpired
	}

	if expiresAt := time.Now().Add(sessionTTL); expiresAt.Sub(session.ExpiresAt) > sessionExtendStep {
		if err := s.sessionRepo.Extend(ctx, session.ID, expiresAt); err != nil {
			slog.WarnContext(ctx, "failed to extend session", "user_id", user.ID, "error", err)
		}
	}
	return s.issueTokens(ctx, &user, refreshToken)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	err := s.sessionRepo.DeleteByToken(ctx, pkg.HashRefreshToken(refreshToken))
	if err != nil {
		slog.ErrorContext(ctx, "logout failed", "error", err)
	}
	return err
}
