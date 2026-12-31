package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/storage"

	"gorm.io/gorm"
)

type UserService interface {
	GetProfile(ctx context.Context, req *dto.GetProfileRequest) (*dto.GetProfileResponse, error)
	GetMe(ctx context.Context, userID string) (*dto.GetMeResponse, error)
	UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error)
	UploadProfileImage(ctx context.Context, req *dto.UploadProfileImageRequest) (*dto.UploadProfileImageResponse, error)
	DeleteProfileImage(ctx context.Context, userID string) error
	// DeleteAccount는 계정과 모든 데이터를 지운다. 실수를 막기 위해 아이디를 한 번 더 받는다.
	DeleteAccount(ctx context.Context, userID, confirmUsername string) error
}

type userService struct {
	db               *gorm.DB
	userRepo         repository.UserRepository
	orbitRepo        repository.OrbitRepository
	blockRepo        repository.BlockRepository
	eventRepo        repository.EventRepository
	feedRepo         repository.FeedRepository
	notificationRepo repository.NotificationRepository
	fileStorage      storage.FileStorage
}

func NewUserService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	orbitRepo repository.OrbitRepository,
	blockRepo repository.BlockRepository,
	eventRepo repository.EventRepository,
	feedRepo repository.FeedRepository,
	notificationRepo repository.NotificationRepository,
	fileStorage storage.FileStorage,

) UserService {
	return &userService{
		db:               db,
		userRepo:         userRepo,
		orbitRepo:        orbitRepo,
		blockRepo:        blockRepo,
		eventRepo:        eventRepo,
		feedRepo:         feedRepo,
		notificationRepo: notificationRepo,
		fileStorage:      fileStorage,
	}
}

func (s *userService) GetProfile(ctx context.Context, req *dto.GetProfileRequest) (*dto.GetProfileResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch user profile", "username", req.Username, "error", err)
		return nil, err
	}
	if req.RequesterUserId != "" {
		// 나를 차단한 사람은 없는 사람과 똑같이 보인다.
		blocked, err := s.blockRepo.Exists(ctx, nil, user.ID, req.RequesterUserId)
		if err != nil {
			slog.ErrorContext(ctx, "failed to check block", "requester_id", req.RequesterUserId, "target_id", user.ID, "error", err)
			return nil, err
		}
		if blocked {
			return nil, errcode.UserNotFound
		}
	}
	if user.UserStatus != model.UserStatusActive && user.ID != req.RequesterUserId {
		return nil, errcode.UserUnavailable
	}
	return s.buildProfile(ctx, &user, req.RequesterUserId)
}

func (s *userService) GetMe(ctx context.Context, userID string) (*dto.GetMeResponse, error) {
	user, err := s.userRepo.FindByUserId(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch current user", "user_id", userID, "error", err)
		return nil, err
	}
	profile, err := s.buildProfile(ctx, &user, userID)
	if err != nil {
		return nil, err
	}
	nicknames, err := s.orbitRepo.OrbitingNicknames(ctx, userID, userListLimit)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch orbiting nicknames", "user_id", userID, "error", err)
		return nil, err
	}
	return &dto.GetMeResponse{GetProfileResponse: *profile, OrbitNicknames: nicknames}, nil
}

func (s *userService) buildProfile(ctx context.Context, user *model.User, requesterID string) (*dto.GetProfileResponse, error) {

	gravity, err := s.orbitRepo.CountGravity(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to count gravity", "user_id", user.ID, "error", err)
		return nil, err
	}

	orbit, err := s.orbitRepo.CountOrbit(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to count orbit", "user_id", user.ID, "error", err)
		return nil, err
	}

	isOwner := user.ID == requesterID

	orbitStatus, isBlocked := model.OrbitStatusNone, false
	if requesterID != "" && !isOwner {
		isBlocked, err = s.blockRepo.Exists(ctx, nil, requesterID, user.ID)
		if err != nil {
			slog.ErrorContext(ctx, "failed to check block", "requester_id", requesterID, "target_id", user.ID, "error", err)
			return nil, err
		}
		orbitStatus, err = s.orbitRepo.GetStatus(ctx, nil, requesterID, user.ID)
		if err != nil {
			slog.ErrorContext(ctx, "failed to check orbit status",
				"requester_id", requesterID,
				"target_id", user.ID,
				"error", err,
			)
			return nil, err
		}
	}

	return &dto.GetProfileResponse{
		ID:            user.ID,
		Username:      user.Username,
		Nickname:      user.Nickname,
		ProfileImage:  user.ProfileImage,
		IsOwner:       isOwner,
		OrbitStatus:   orbitStatus,
		OrbitApproval: user.OrbitApproval,
		IsBlocked:     isBlocked,
		Gravity:       gravity,
		Orbit:         orbit,
	}, nil
}

func (s *userService) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	user := &model.User{
		BaseModel: model.BaseModel{ID: req.UserID},
		Nickname:  req.Nickname,
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.userRepo.UpdateProfile(ctx, tx, user); err != nil {
			return err
		}
		if req.OrbitApproval == nil {
			return nil
		}
		if err := s.userRepo.UpdateOrbitApproval(ctx, tx, req.UserID, *req.OrbitApproval); err != nil {
			return err
		}
		if *req.OrbitApproval {
			return nil
		}
		// 승인을 끄면 누구나 바로 Orbit할 수 있으므로 기다리던 요청도 함께 수락한다.
		return s.orbitRepo.AcceptAll(ctx, tx, req.UserID)
	}); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, errcode.NameTaken
		}
		slog.ErrorContext(ctx, "failed to update profile", "user_id", req.UserID, "error", err)
		return nil, err
	}

	slog.InfoContext(ctx, "profile updated", "user_id", user.ID, "nickname", user.Nickname)

	return &dto.UpdateProfileResponse{
		UserID:   user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}

func (s *userService) UploadProfileImage(ctx context.Context, req *dto.UploadProfileImageRequest) (*dto.UploadProfileImageResponse, error) {
	// 기존 이미지 URL을 먼저 조회 (업로드 성공 후 이전 파일 정리용)
	existing, err := s.userRepo.FindByUserId(ctx, req.UserID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch user for profile image upload", "user_id", req.UserID, "error", err)
		return nil, err
	}
	previousImageURL := existing.ProfileImage

	// 1) 스토리지 업로드는 트랜잭션 밖에서 먼저 수행 (DB 트랜잭션 안에서 외부 I/O를 잡아두지 않기 위함)
	newURL, err := s.fileStorage.Upload(storage.UploadInput{
		Key:         storage.ProfileImageKey(req.UserID, req.Image.Ext),
		Reader:      req.Image.Reader(),
		ContentType: req.Image.ContentType,
		Size:        int64(len(req.Image.Data)),
	})
	if err != nil {
		slog.ErrorContext(ctx, "profile image upload to storage failed", "user_id", req.UserID, "error", err)
		return nil, errors.New("이미지 업로드에 실패했습니다")
	}

	// 2) DB 반영은 트랜잭션으로 처리. UpdateProfileImage는 map 기반이라 빈 문자열도 정확히 반영된다.
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.userRepo.UpdateProfileImage(ctx, tx, req.UserID, newURL)
	}); err != nil {
		slog.ErrorContext(ctx, "failed to update profile image in db", "user_id", req.UserID, "error", err)
		// DB 반영 실패 시 방금 업로드한 파일을 정리 (베스트 에포트)
		if delErr := s.fileStorage.Delete(newURL); delErr != nil {
			slog.ErrorContext(ctx, "failed to cleanup orphaned profile image after db failure", "url", newURL, "error", delErr)
		}
		return nil, err
	}

	// 3) 이전 이미지가 있었다면 커밋 성공 후 정리 (실패해도 응답에는 영향 없음 — 베스트 에포트)
	if previousImageURL != "" && previousImageURL != newURL {
		if delErr := s.fileStorage.Delete(previousImageURL); delErr != nil {
			slog.ErrorContext(ctx, "failed to delete previous profile image", "url", previousImageURL, "error", delErr)
		}
	}

	slog.InfoContext(ctx, "profile image updated", "user_id", req.UserID, "url", newURL)

	return &dto.UploadProfileImageResponse{ProfileImage: newURL}, nil
}

func (s *userService) DeleteProfileImage(ctx context.Context, userID string) error {
	existing, err := s.userRepo.FindByUserId(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch user for profile image deletion", "user_id", userID, "error", err)
		return err
	}
	if existing.ProfileImage == "" {
		return nil // 이미 기본 이미지 상태 — 별도 처리 불필요
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.userRepo.UpdateProfileImage(ctx, tx, userID, "")
	}); err != nil {
		slog.ErrorContext(ctx, "failed to clear profile image in db", "user_id", userID, "error", err)
		return err
	}

	if delErr := s.fileStorage.Delete(existing.ProfileImage); delErr != nil {
		slog.ErrorContext(ctx, "failed to delete profile image file", "url", existing.ProfileImage, "error", delErr)
	}

	slog.InfoContext(ctx, "profile image deleted", "user_id", userID)

	return nil
}

// ErrConfirmMismatch는 탈퇴 확인용 아이디가 다를 때 반환한다.

func (s *userService) DeleteAccount(ctx context.Context, userID, confirmUsername string) error {
	user, err := s.userRepo.FindByUserId(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil // 이미 삭제됨
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch user for account deletion", "user_id", userID, "error", err)
		return err
	}
	if user.Username != confirmUsername {
		return errcode.ConfirmMismatch
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.userRepo.DeleteAccount(ctx, tx, userID)
	}); err != nil {
		slog.ErrorContext(ctx, "failed to delete account", "user_id", userID, "error", err)
		return err
	}

	// 파일은 되돌릴 수 없으므로 DB 삭제가 확정된 뒤에 지운다.
	if user.ProfileImage != "" {
		if err := s.fileStorage.Delete(user.ProfileImage); err != nil {
			slog.ErrorContext(ctx, "failed to delete profile image of deleted account", "url", user.ProfileImage, "error", err)
		}
	}
	slog.InfoContext(ctx, "account deleted", "user_id", userID)
	return nil
}
