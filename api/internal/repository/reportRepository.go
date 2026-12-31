package repository

import (
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReportRepository interface {
	// Create는 처리하지 않은 같은 신고가 있으면 저장하지 않고 false를 반환한다.
	Create(report *model.Report) (created bool, err error)
	CountSince(reporterID string, since time.Time) (int64, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) Create(report *model.Report) (bool, error) {
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(report)
	return res.RowsAffected > 0, res.Error
}

func (r *reportRepository) CountSince(reporterID string, since time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.Report{}).
		Where("reporter_id = ? AND created_at >= ?", reporterID, since).
		Count(&count).Error
	return count, err
}
