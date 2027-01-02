package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"planet/internal/config"
	"planet/internal/database"
	"planet/internal/devdata"
	"planet/internal/dto"
	"planet/internal/handler"
	"planet/internal/middleware"
	"planet/internal/oauth"
	"planet/internal/pkg"
	"planet/internal/pkg/logger"
	"planet/internal/repository"
	"planet/internal/service"
	"planet/internal/storage"
	"planet/internal/webpush"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	appLogger := logger.New()
	slog.SetDefault(appLogger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	pkg.InitToken(cfg)

	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}
	slog.Info("database connected")

	if err := database.Migrate(db); err != nil {
		slog.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}
	slog.Info("migration completed")

	var testAccounts []dto.TestAccount
	if cfg.App.TestData {
		if err := devdata.Fill(context.Background(), db, time.Now()); err != nil {
			slog.Error("failed to fill test data", "error", err)
			os.Exit(1)
		}
		testAccounts = devdata.Accounts()
		slog.Warn("test data is on: anyone can log in to test accounts", "accounts", len(testAccounts))
	}

	// 파일 스토리지 — 현재는 로컬 디스크 구현체만 존재.
	// 배포 플랫폼이 정해지면 이 부분만 다른 구현체로 교체하면 됨 (서비스/핸들러 코드는 변경 불필요).
	uploadDir := "./uploads"
	baseURL := fmt.Sprintf("http://localhost:%s/uploads", cfg.App.Port)
	if cfg.App.ProfileImageUpload {
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			slog.Error("failed to create upload dir", "dir", uploadDir, "error", err)
			os.Exit(1)
		}
	}
	fileStorage := storage.NewLocalFileStorage(uploadDir, baseURL)
	slog.Info("file storage initialized", "backend", "local", "upload_enabled", cfg.App.ProfileImageUpload)

	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	orbitRepo := repository.NewOrbitRepository(db)
	feedRepo := repository.NewFeedRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	reactionRepo := repository.NewReactionRepository(db)
	pushRepo := repository.NewPushRepository(db)
	blockRepo := repository.NewBlockRepository(db)
	reportRepo := repository.NewReportRepository(db)

	oauthVerifier := oauth.NewVerifier(oauth.Credentials(cfg.Kakao), oauth.Credentials(cfg.Naver))

	var pushSender service.PushSender
	if cfg.Push.PrivateKey == "" {
		slog.Warn("push notifications disabled: VAPID_PRIVATE_KEY is not set")
	} else {
		client, err := webpush.New(cfg.Push.PrivateKey, cfg.Push.Subject)
		if err != nil {
			slog.Error("invalid push config", "error", err)
			os.Exit(1)
		}
		pushSender = client
	}
	pushSvc := service.NewPushService(pushRepo, userRepo, pushSender)

	authSvc := service.NewAuthService(db, userRepo, fileStorage, oauthVerifier, sessionRepo)
	eventSvc := service.NewEventService(db, eventRepo, feedRepo, reactionRepo, notificationRepo, pushSvc)
	userSvc := service.NewUserService(db, userRepo, orbitRepo, blockRepo, eventRepo, feedRepo, notificationRepo, fileStorage)
	orbitSvc := service.NewOrbitService(db, userRepo, orbitRepo, blockRepo, notificationRepo, pushSvc)
	searchSvc := service.NewSearchService(db, userRepo, orbitRepo)
	feedSvc := service.NewFeedService(db, feedRepo)
	notificationSvc := service.NewNotificationService(notificationRepo)
	reactionSvc := service.NewReactionService(db, reactionRepo, eventRepo, notificationRepo, pushSvc)
	blockSvc := service.NewBlockService(db, userRepo, blockRepo, orbitRepo, notificationRepo)
	reportSvc := service.NewReportService(reportRepo, userRepo, eventRepo)
	reminderSvc := service.NewReminderService(db, eventRepo, notificationRepo, pushSvc)

	authHandler := handler.NewAuthHandler(authSvc, cfg.App.ProfileImageUpload)
	eventHandler := handler.NewEventHandler(eventSvc)
	userHandler := handler.NewUserHandler(userSvc, cfg.App.ProfileImageUpload)
	orbitHandler := handler.NewOrbitHandler(orbitSvc)
	searchHandler := handler.NewSearchHandler(searchSvc)
	feedHandler := handler.NewFeedHandler(feedSvc)
	notificationHandler := handler.NewNotificationHandler(notificationSvc, pushSvc)
	reactionHandler := handler.NewReactionHandler(reactionSvc)
	systemHandler := handler.NewSystemHandler(db, cfg.App.ProfileImageUpload, testAccounts)
	safetyHandler := handler.NewSafetyHandler(blockSvc, reportSvc)

	// gin.Default()의 로거와 복구는 형식이 달라 쓰지 않는다.
	// LogRequests가 바깥에 있어야 panic으로 끝난 요청도 기록된다.
	r := gin.New()
	// 요청이 보낸 X-Forwarded-For를 그대로 믿으면 로그의 IP를 속일 수 있다.
	if err := r.SetTrustedProxies(nil); err != nil {
		slog.Error("failed to set trusted proxies", "error", err)
		os.Exit(1)
	}
	r.Use(middleware.LogRequests, middleware.Recover)
	r.Use(limitBody)

	// 로컬 스토리지에 저장된 파일 서빙 (프로덕션 스토리지로 교체되면 이 라인은 제거)
	// nosniff: 브라우저가 업로드 파일을 HTML 등 다른 형식으로 추측해 실행하지 못하게 한다.
	uploads := r.Group("/uploads", func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
	})
	uploads.Static("/", uploadDir)

	handler.RegisterRoutes(
		r,
		cfg.App.PasswordLogin,
		cfg.App.TestData,
		cfg.App.InternalAPIKey,
		authHandler,
		eventHandler,
		userHandler,
		orbitHandler,
		searchHandler,
		feedHandler,
		notificationHandler,
		reactionHandler,
		safetyHandler,
		systemHandler,
	)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.App.Port),
		Handler: r,
		// 아주 느리게 보내거나 받으며 연결을 붙잡아 두는 요청을 끊는다.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	go func() {
		slog.Info("server running", "port", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	reminderCtx, stopReminders := context.WithCancel(context.Background())
	remindersDone := make(chan struct{})
	go func() {
		defer close(remindersDone)
		reminderSvc.Run(reminderCtx)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "error", err)
		os.Exit(1)
	}
	// 알림을 만드는 쪽을 먼저 멈추고, 남은 알림을 마저 보낸다.
	stopReminders()
	<-remindersDone
	pushSvc.Close(ctx)
	slog.Info("server exited")
}

// 가장 큰 요청인 프로필 이미지(5MB)보다 넉넉한 크기. 더 작은 제한은 핸들러가 따로 둔다.
const maxBodySize = 8 << 20

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodySize)
	c.Next()
}
