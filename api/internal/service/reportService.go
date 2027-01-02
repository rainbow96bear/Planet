package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 한 사람이 하루에 보낼 수 있는 신고 수. 신고를 쏟아내 다른 신고를 묻히게 하는 것을 막는다.
const dailyReportLimit = 20

type ReportService interface {
	// Create는 신고를 저장한다. 처리하지 않은 같은 신고가 있으면 그대로 성공한다.
	Create(ctx context.Context, req *dto.CreateReportRequest) error
}

type reportService struct {
	reportRepo repository.ReportRepository
	userRepo   repository.UserRepository
	eventRepo  repository.EventRepository
}

func NewReportService(
	reportRepo repository.ReportRepository,
	userRepo repository.UserRepository,
	eventRepo repository.EventRepository,
) ReportService {
	return &reportService{reportRepo: reportRepo, userRepo: userRepo, eventRepo: eventRepo}
}

func (s *reportService) Create(ctx context.Context, req *dto.CreateReportRequest) error {
	owner, snapshot, err := s.target(ctx, req)
	if err != nil {
		if !errors.Is(err, errcode.UserNotFound) && !errors.Is(err, errcode.EventNotFound) {
			slog.ErrorContext(ctx, "report failed: target lookup", "target_type", req.TargetType, "target_id", req.TargetID, "error", err)
		}
		return err
	}
	if owner == req.ReporterID {
		return errcode.SelfReport
	}

	sent, err := s.reportRepo.CountSince(ctx, req.ReporterID, time.Now().Add(-24*time.Hour))
	if err != nil {
		slog.ErrorContext(ctx, "failed to count reports", "reporter_id", req.ReporterID, "error", err)
		return err
	}
	if sent >= dailyReportLimit {
		return errcode.TooManyReports
	}

	report := &model.Report{
		ReporterID:   req.ReporterID,
		TargetType:   req.TargetType,
		TargetID:     req.TargetID,
		TargetUserID: owner,
		Reason:       req.Reason,
		Detail:       strings.TrimSpace(req.Detail),
		Snapshot:     snapshot,
	}
	created, err := s.reportRepo.Create(ctx, report)
	if err != nil {
		slog.ErrorContext(ctx, "failed to save report", "reporter_id", req.ReporterID, "target_id", req.TargetID, "error", err)
		return err
	}
	if created {
		// 운영자가 알아챌 수 있도록 남긴다. 신고 내용은 개인적인 글이라 로그에 적지 않는다.
		slog.WarnContext(ctx, "report received", "report_id", report.ID, "target_type", req.TargetType, "reason", req.Reason)
	}
	return nil
}

// target은 신고 대상의 주인과 지금 내용을 찾는다.
func (s *reportService) target(ctx context.Context, req *dto.CreateReportRequest) (ownerID, snapshot string, err error) {
	if req.TargetType == model.ReportTargetEvent {
		// 볼 수 없는 일정은 신고로도 존재를 확인할 수 없게 한다.
		event, err := s.eventRepo.GetVisibleEvent(ctx, req.TargetID, req.ReporterID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", errcode.EventNotFound
		}
		if err != nil {
			return "", "", err
		}
		return event.UserID, joinLines(event.Title, event.Place, event.Link, event.Description), nil
	}

	// 상대가 나를 먼저 차단했더라도 신고할 수 있다.
	user, err := s.userRepo.FindByUserId(ctx, req.TargetID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", errcode.UserNotFound
	}
	if err != nil {
		return "", "", err
	}
	return user.ID, strings.TrimSpace(user.Nickname + " @" + user.Username + "\n" + user.ProfileImage), nil
}

// joinLines는 빈 항목을 빼고 한 줄에 하나씩 적는다.
func joinLines(parts ...string) string {
	parts = slices.DeleteFunc(parts, func(s string) bool { return strings.TrimSpace(s) == "" })
	return strings.Join(parts, "\n")
}
