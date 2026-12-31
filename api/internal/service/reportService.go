package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 한 사람이 하루에 보낼 수 있는 신고 수. 신고를 쏟아내 다른 신고를 묻히게 하는 것을 막는다.
const dailyReportLimit = 20

var (
	ErrSelfReport     = errors.New("자기 자신은 신고할 수 없습니다")
	ErrTooManyReports = errors.New("오늘 보낼 수 있는 신고를 모두 보냈습니다. 내일 다시 시도해 주세요")
)

type ReportService interface {
	// Create는 신고를 저장한다. 처리하지 않은 같은 신고가 있으면 그대로 성공한다.
	Create(*dto.CreateReportRequest) error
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

func (s *reportService) Create(req *dto.CreateReportRequest) error {
	owner, snapshot, err := s.target(req)
	if err != nil {
		if !errors.Is(err, ErrUserNotFound) && !errors.Is(err, ErrEventNotFound) {
			slog.Error("report failed: target lookup", "target_type", req.TargetType, "target_id", req.TargetID, "error", err)
		}
		return err
	}
	if owner == req.ReporterID {
		return ErrSelfReport
	}

	sent, err := s.reportRepo.CountSince(req.ReporterID, time.Now().Add(-24*time.Hour))
	if err != nil {
		slog.Error("failed to count reports", "reporter_id", req.ReporterID, "error", err)
		return err
	}
	if sent >= dailyReportLimit {
		return ErrTooManyReports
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
	created, err := s.reportRepo.Create(report)
	if err != nil {
		slog.Error("failed to save report", "reporter_id", req.ReporterID, "target_id", req.TargetID, "error", err)
		return err
	}
	if created {
		// 운영자가 알아챌 수 있도록 남긴다. 신고 내용은 개인적인 글이라 로그에 적지 않는다.
		slog.Warn("report received", "report_id", report.ID, "target_type", req.TargetType, "reason", req.Reason)
	}
	return nil
}

// target은 신고 대상의 주인과 지금 내용을 찾는다.
func (s *reportService) target(req *dto.CreateReportRequest) (ownerID, snapshot string, err error) {
	if req.TargetType == model.ReportTargetEvent {
		// 볼 수 없는 일정은 신고로도 존재를 확인할 수 없게 한다.
		event, err := s.eventRepo.GetVisibleEvent(req.TargetID, req.ReporterID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", ErrEventNotFound
		}
		if err != nil {
			return "", "", err
		}
		return event.UserID, strings.TrimSpace(event.Title + "\n" + event.Description), nil
	}

	// 상대가 나를 먼저 차단했더라도 신고할 수 있다.
	user, err := s.userRepo.FindByUserId(req.TargetID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", ErrUserNotFound
	}
	if err != nil {
		return "", "", err
	}
	return user.ID, strings.TrimSpace(user.Nickname + " @" + user.Username + "\n" + user.ProfileImage), nil
}
