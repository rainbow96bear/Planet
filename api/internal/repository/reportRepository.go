package repository

import (
	"context"
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReportRepository interface {
	// Create는 처리하지 않은 같은 신고가 있으면 저장하지 않고 false를 반환한다.
	Create(ctx context.Context, report *model.Report) (created bool, err error)
	CountSince(ctx context.Context, reporterID string, since time.Time) (int64, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) Create(ctx context.Context, report *model.Report) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(report)
	return res.RowsAffected > 0, res.Error
}

func (r *reportRepository) CountSince(ctx context.Context, reporterID string, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Report{}).
		Where("reporter_id = ? AND created_at >= ?", reporterID, since).
		Count(&count).Error
	return count, err
}
