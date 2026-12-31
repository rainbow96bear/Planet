package service

import (
	"context"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type SearchService interface {
	SearchUsers(ctx context.Context, req *dto.SearchUsersRequest) ([]*dto.SearchUsersResponse, error)
}

type searchService struct {
	db        *gorm.DB
	userRepo  repository.UserRepository
	orbitRepo repository.OrbitRepository
}

func NewSearchService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	orbitRepo repository.OrbitRepository,
) SearchService {
	return &searchService{
		db:        db,
		userRepo:  userRepo,
		orbitRepo: orbitRepo,
	}
}

func (s *searchService) SearchUsers(ctx context.Context, req *dto.SearchUsersRequest) ([]*dto.SearchUsersResponse, error) {
	users, err := s.userRepo.SearchByKeyword(ctx, req.Q, req.RequesterUserId)
	if err != nil {
		slog.ErrorContext(ctx, "failed to search users", "query", req.Q, "error", err)
		return nil, err
	}

	orbiting := map[string]bool{}
	if req.RequesterUserId != "" && len(users) > 0 {
		ids := make([]string, len(users))
		for i, u := range users {
			ids[i] = u.ID
		}
		if orbiting, err = s.orbitRepo.AcceptedAmong(ctx, req.RequesterUserId, ids); err != nil {
			slog.ErrorContext(ctx, "failed to check orbit status", "requester_id", req.RequesterUserId, "error", err)
			return nil, err
		}
	}

	result := make([]*dto.SearchUsersResponse, len(users))
	for i, u := range users {
		result[i] = &dto.SearchUsersResponse{
			UserId:       u.ID,
			Username:     u.Username,
			Nickname:     u.Nickname,
			ProfileImage: u.ProfileImage,
			IsOrbiting:   orbiting[u.ID],
		}
	}
	return result, nil
}
