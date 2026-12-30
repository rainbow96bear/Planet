package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/storage"

	"gorm.io/gorm"
)

type UserService interface {
	GetProfile(*dto.GetProfileRequest) (*dto.GetProfileResponse, error)
	EnterOrbit(*dto.EnterOrbitRequest) (*dto.EnterOrbitResponse, error)
	LeaveOrbit(*dto.LeaveOrbitRequest) (*dto.LeaveOrbitResponse, error)
	UpdateProfile(*dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error)
	UploadProfileImage(*dto.UploadProfileImageRequest) (*dto.UploadProfileImageResponse, error)
	DeleteProfileImage(userID string) error
}

type userService struct {
	db               *gorm.DB
	userRepo         repository.UserRepository
	orbitRepo        repository.OrbitRepository
	taskRepo         repository.TaskRepository
	feedRepo         repository.FeedRepository
	notificationRepo repository.NotificationRepository
	fileStorage      storage.FileStorage
}

func NewUserService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	orbitRepo repository.OrbitRepository,
	taskRepo repository.TaskRepository,
	feedRepo repository.FeedRepository,
	notificationRepo repository.NotificationRepository,
	fileStorage storage.FileStorage,

) UserService {
	return &userService{
		db:               db,
		userRepo:         userRepo,
		orbitRepo:        orbitRepo,
		taskRepo:         taskRepo,
		feedRepo:         feedRepo,
		notificationRepo: notificationRepo,
		fileStorage:      fileStorage,
	}
}

func (s *userService) GetProfile(req *dto.GetProfileRequest) (*dto.GetProfileResponse, error) {
	user, err := s.userRepo.FindByUserId(req.UserId)
	if err != nil {
		slog.Error("failed to fetch user profile", "user_id", req.UserId, "error", err)
		return nil, err
	}

	gravity, err := s.orbitRepo.CountGravity(req.UserId)
	if err != nil {
		slog.Error("failed to count gravity", "user_id", req.UserId, "error", err)
		return nil, err
	}

	orbit, err := s.orbitRepo.CountOrbit(req.UserId)
	if err != nil {
		slog.Error("failed to count orbit", "user_id", req.UserId, "error", err)
		return nil, err
	}

	isOwner := req.UserId == req.RequesterUserId

	var isOrbiting bool
	if req.RequesterUserId != "" && !isOwner {
		isOrbiting, err = s.orbitRepo.IsOrbiting(req.RequesterUserId, req.UserId)
		if err != nil {
			slog.Error("failed to check orbit status",
				"requester_id", req.RequesterUserId,
				"target_id", req.UserId,
				"error", err,
			)
			return nil, err
		}
	}

	return &dto.GetProfileResponse{
		Username:     user.Username,
		Nickname:     user.Nickname,
		ProfileImage: user.ProfileImage,
		IsOwner:      isOwner,
		IsOrbiting:   isOrbiting,
		Gravity:      gravity,
		Orbit:        orbit,
	}, nil
}

func (s *userService) EnterOrbit(req *dto.EnterOrbitRequest) (*dto.EnterOrbitResponse, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.orbitRepo.EnterOrbit(tx, &model.Orbit{
			OrbiterID: req.OrbiterID,
			OrbitedID: req.OrbitedID,
		}); err != nil {
			// unique constraint 위반(정상적인 중복 진입)일 수도, 다른 DB 오류일 수도 있어
			// 사용자에게는 동일한 메시지를 주되 실제 원인은 남겨둔다.
			slog.Warn("enter orbit failed",
				"orbiter_id", req.OrbiterID,
				"orbited_id", req.OrbitedID,
				"error", err,
			)
			return errors.New("이미 궤도에 진입했습니다")
		}

		if err := s.notificationRepo.Upsert(tx, &model.Notification{
			ReceiverID: req.OrbitedID,
			ActorID:    req.OrbiterID,
			TargetID:   req.OrbiterID,
			TargetType: model.NotificationTargetTypeUser,
			Type:       model.NotificationTypeOrbitEntered,
		}); err != nil {
			slog.Error("failed to create orbit notification",
				"orbiter_id", req.OrbiterID,
				"orbited_id", req.OrbitedID,
				"error", err,
			)
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dto.EnterOrbitResponse{IsOrbiting: true}, nil
}

func (s *userService) LeaveOrbit(req *dto.LeaveOrbitRequest) (*dto.LeaveOrbitResponse, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.orbitRepo.LeaveOrbit(tx, req.OrbiterID, req.OrbitedID); err != nil {
			slog.Error("failed to leave orbit",
				"orbiter_id", req.OrbiterID,
				"orbited_id", req.OrbitedID,
				"error", err,
			)
			return err
		}

		if err := s.notificationRepo.DeleteByActorAndTask(
			tx,
			req.OrbiterID,
			req.OrbiterID,
			model.NotificationTypeOrbitEntered,
		); err != nil {
			slog.Error("failed to delete orbit notification",
				"orbiter_id", req.OrbiterID,
				"orbited_id", req.OrbitedID,
				"error", err,
			)
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dto.LeaveOrbitResponse{IsOrbiting: false}, nil
}

func (s *userService) UpdateProfile(req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	user := &model.User{
		BaseModel: model.BaseModel{ID: req.UserID},
		Nickname:  req.Nickname,
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return s.userRepo.UpdateProfile(tx, user)
	}); err != nil {
		slog.Error("failed to update profile", "user_id", req.UserID, "error", err)
		return nil, err
	}

	slog.Info("profile updated", "user_id", user.ID, "nickname", user.Nickname)

	return &dto.UpdateProfileResponse{
		UserID:   user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}

func (s *userService) UploadProfileImage(req *dto.UploadProfileImageRequest) (*dto.UploadProfileImageResponse, error) {
	// 기존 이미지 URL을 먼저 조회 (업로드 성공 후 이전 파일 정리용)
	existing, err := s.userRepo.FindByUserId(req.UserID)
	if err != nil {
		slog.Error("failed to fetch user for profile image upload", "user_id", req.UserID, "error", err)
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
		slog.Error("profile image upload to storage failed", "user_id", req.UserID, "error", err)
		return nil, errors.New("이미지 업로드에 실패했습니다")
	}

	// 2) DB 반영은 트랜잭션으로 처리. UpdateProfileImage는 map 기반이라 빈 문자열도 정확히 반영된다.
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return s.userRepo.UpdateProfileImage(tx, req.UserID, newURL)
	}); err != nil {
		slog.Error("failed to update profile image in db", "user_id", req.UserID, "error", err)
		// DB 반영 실패 시 방금 업로드한 파일을 정리 (베스트 에포트)
		if delErr := s.fileStorage.Delete(newURL); delErr != nil {
			slog.Error("failed to cleanup orphaned profile image after db failure", "url", newURL, "error", delErr)
		}
		return nil, err
	}

	// 3) 이전 이미지가 있었다면 커밋 성공 후 정리 (실패해도 응답에는 영향 없음 — 베스트 에포트)
	if previousImageURL != "" && previousImageURL != newURL {
		if delErr := s.fileStorage.Delete(previousImageURL); delErr != nil {
			slog.Error("failed to delete previous profile image", "url", previousImageURL, "error", delErr)
		}
	}

	slog.Info("profile image updated", "user_id", req.UserID, "url", newURL)

	return &dto.UploadProfileImageResponse{ProfileImage: newURL}, nil
}

func (s *userService) DeleteProfileImage(userID string) error {
	existing, err := s.userRepo.FindByUserId(userID)
	if err != nil {
		slog.Error("failed to fetch user for profile image deletion", "user_id", userID, "error", err)
		return err
	}
	if existing.ProfileImage == "" {
		return nil // 이미 기본 이미지 상태 — 별도 처리 불필요
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return s.userRepo.UpdateProfileImage(tx, userID, "")
	}); err != nil {
		slog.Error("failed to clear profile image in db", "user_id", userID, "error", err)
		return err
	}

	if delErr := s.fileStorage.Delete(existing.ProfileImage); delErr != nil {
		slog.Error("failed to delete profile image file", "url", existing.ProfileImage, "error", delErr)
	}

	slog.Info("profile image deleted", "user_id", userID)

	return nil
}
