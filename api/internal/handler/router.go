package handler

import (
	"planet/internal/errcode"
	"planet/internal/middleware"
	"planet/internal/pkg"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	r *gin.Engine,
	passwordLogin bool,
	testLogin bool,
	internalAPIKey string,
	authHandler AuthHandler,
	eventHandler EventHandler,
	userHandler UserHandler,
	orbitHandler OrbitHandler,
	searchHandler SearchHandler,
	feedHandler FeedHandler,
	notificationHandler NotificationHandler,
	reactionHandler ReactionHandler,
	safetyHandler SafetyHandler,
	systemHandler SystemHandler,
) {

	r.GET(HealthPath, systemHandler.Health)
	r.NoRoute(func(c *gin.Context) { pkg.Fail(c, errcode.NoRoute) })

	v1 := r.Group("/api/v1", requireValidIDs)
	if internalAPIKey != "" {
		v1.Use(middleware.RequireInternalKey(internalAPIKey))
	}
	{
		v1.GET("/config", systemHandler.GetConfig)
		v1.POST("/client-errors", middleware.OptionalAuthMiddleware(), systemHandler.ReportClientError)

		auth := v1.Group("/auth")
		{
			auth.GET("/check", authHandler.CheckUsername)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
			auth.POST("/signup/oauth", authHandler.CreateOAuthUser)
			auth.POST("/login/oauth", authHandler.OauthLogin)
			if passwordLogin {
				auth.POST("/signup", authHandler.CreateUser)
				auth.POST("/login", authHandler.Login)
			}
			if testLogin {
				auth.POST("/login/test", authHandler.LoginTestAccount)
			}
		}

		// 공개 일정은 링크를 받은 비로그인 사용자도 볼 수 있다.
		v1.GET("/events/:event_id", middleware.OptionalAuthMiddleware(), eventHandler.GetEvent)

		events := v1.Group("/events")
		events.Use(middleware.AuthMiddleware())
		{
			events.POST("", eventHandler.CreateEvent)
			events.PATCH("/:event_id", eventHandler.UpdateEvent)
			events.DELETE("/:event_id", eventHandler.DeleteEvent)
			events.PUT("/:event_id/completion", eventHandler.SetCompletion)

			events.POST("/:event_id/copy", eventHandler.CopyEvent)
			events.DELETE("/:event_id/copy", eventHandler.RemoveCopy)
			events.POST("/:event_id/reactions", reactionHandler.AddReaction)
			events.DELETE("/:event_id/reactions", reactionHandler.RemoveReaction)
		}

		// 로그인한 사용자 본인
		me := v1.Group("/me")
		me.Use(middleware.AuthMiddleware())
		{
			me.GET("", userHandler.GetMe)
			me.DELETE("", userHandler.DeleteAccount)
			me.GET("/orbit-events", eventHandler.GetOrbitEventsByMonth)
			me.GET("/orbits", orbitHandler.GetOrbiting) // 내가 Orbit한 사람과 보낸 요청
			me.GET("/blocks", safetyHandler.GetBlocked)

			me.GET("/notification-settings", notificationHandler.GetSettings)
			me.PATCH("/notification-settings", notificationHandler.UpdateSettings)
			me.PUT("/push-subscription", notificationHandler.SavePushSubscription)
			me.DELETE("/push-subscription", notificationHandler.DeletePushSubscription)
		}

		profiles := v1.Group("/profiles")
		profiles.Use(middleware.OptionalAuthMiddleware())
		{
			profiles.GET("/:username", userHandler.GetProfile)
		}

		users := v1.Group("/users")
		users.Use(middleware.OptionalAuthMiddleware())
		{
			users.GET("/:userid/events", eventHandler.GetEventsByMonth)
		}

		usersProtected := v1.Group("/users")
		usersProtected.Use(middleware.AuthMiddleware())
		{
			usersProtected.PATCH("/:userid", userHandler.UpdateProfile)
			usersProtected.POST("/:userid/profile-image", userHandler.UploadProfileImage)
			usersProtected.DELETE("/:userid/profile-image", userHandler.DeleteProfileImage)
			usersProtected.POST("/:userid/orbit", orbitHandler.Enter)
			usersProtected.DELETE("/:userid/orbit", orbitHandler.Leave)
			usersProtected.PUT("/:userid/block", safetyHandler.Block)
			usersProtected.DELETE("/:userid/block", safetyHandler.Unblock)
		}

		v1.POST("/reports", middleware.AuthMiddleware(), safetyHandler.CreateReport)

		// 나를 Orbit한 사람과 받은 요청
		orbiters := v1.Group("/orbiters")
		orbiters.Use(middleware.AuthMiddleware())
		{
			orbiters.GET("", orbitHandler.GetOrbiters)
			orbiters.POST("/:userid/accept", orbitHandler.AcceptOrbiter)
			orbiters.DELETE("/:userid", orbitHandler.RemoveOrbiter)
		}

		search := v1.Group("/search")
		search.Use(middleware.OptionalAuthMiddleware())
		{
			search.GET("/users", searchHandler.SearchUsers)
		}

		feed := v1.Group("/feed")
		feed.Use(middleware.OptionalAuthMiddleware())
		{
			feed.GET("", feedHandler.GetFeed)
			feed.GET("/explore", feedHandler.GetExploreFeed)
		}

		notifications := v1.Group("/notifications")
		notifications.Use(middleware.AuthMiddleware())
		{
			notifications.GET("", notificationHandler.GetNotifications)
			notifications.GET("/unread-count", notificationHandler.GetUnreadCount)
			notifications.PATCH("/read-all", notificationHandler.MarkAllAsRead)
		}
	}
}
