package service

import (
	"context"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/repository"

	"gorm.io/gorm"
)

// 화면(web/src/lib/api)은 이보다 적게 오면 마지막으로 본다.
const feedPageSize = 20

type FeedService interface {
	GetFeed(ctx context.Context, userID string, page dto.PageQuery) ([]*dto.GetFeedResponse, error)
	GetExploreFeed(ctx context.Context, userID string, page dto.PageQuery) ([]*dto.GetFeedResponse, error)
}

type feedService struct {
	db       *gorm.DB
	feedRepo repository.FeedRepository
}

func NewFeedService(
	db *gorm.DB,
	feedRepo repository.FeedRepository,
) FeedService {
	return &feedService{
		db:       db,
		feedRepo: feedRepo,
	}
}

func (s *feedService) GetFeed(ctx context.Context, userID string, page dto.PageQuery) ([]*dto.GetFeedResponse, error) {
	feed, err := s.feedRepo.FindFeed(ctx, userID, page, feedPageSize)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch feed", "user_id", userID, "error", err)
		return nil, err
	}
	return feed, nil
}

func (s *feedService) GetExploreFeed(ctx context.Context, userID string, page dto.PageQuery) ([]*dto.GetFeedResponse, error) {
	feed, err := s.feedRepo.FindExploreFeed(ctx, userID, page, feedPageSize)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch explore feed", "user_id", userID, "error", err)
		return nil, err
	}
	return feed, nil
}
