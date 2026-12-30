package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes 注册用户相关路由（需要认证）
func RegisterUserRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	authenticated := v1.Group("")
	authenticated.Use(gin.HandlerFunc(jwtAuth))
	authenticated.Use(middleware.BackendModeUserGuard(settingService))
	// 面板全局按用户限流：防止单个账号高频刷接口打爆数据库
	authenticated.Use(panelRateLimiter.Global())
	// 用户管理面变更类操作入审计（含 TOTP 启用/禁用、step-up 验证、密码修改等安全事件）
	authenticated.Use(gin.HandlerFunc(auditLog))
	{
		// 用户接口
		user := authenticated.Group("/user")
		{
			user.GET("/profile", h.User.GetProfile)
			if h.MCPOAuth != nil {
				user.GET("/mcp/config", h.MCPOAuth.ConnectionConfig)
				user.GET("/mcp/grants", h.MCPOAuth.ListGrants)
				user.DELETE("/mcp/grants/:id", h.MCPOAuth.RevokeGrant)
				user.GET("/mcp/authorize", h.MCPOAuth.Preview)
				user.POST("/mcp/authorize", h.MCPOAuth.Decide)
			}
			user.PUT("/password", h.User.ChangePassword)
			user.PUT("", h.User.UpdateProfile)
			user.GET("/aff", h.User.GetAffiliate)
			user.POST("/aff/transfer", h.User.TransferAffiliateQuota)
			user.POST("/account-bindings/email/send-code", h.User.SendEmailBindingCode)
			user.POST("/account-bindings/email", h.User.BindEmailIdentity)
			user.DELETE("/account-bindings/:provider", h.User.UnbindIdentity)
			user.POST("/auth-identities/bind/start", h.User.StartIdentityBinding)
			user.GET("/api-keys/:id/usage/daily", panelRateLimiter.Heavy(), h.Usage.GetMyAPIKeyDailyUsage)
			user.GET("/platform-quotas", h.User.GetMyPlatformQuotas)

			// 通知邮箱管理
			notifyEmail := user.Group("/notify-email")
			{
				notifyEmail.POST("/send-code", h.User.SendNotifyEmailCode)
				notifyEmail.POST("/verify", h.User.VerifyNotifyEmail)
				notifyEmail.PUT("/toggle", h.User.ToggleNotifyEmail)
				notifyEmail.DELETE("", h.User.RemoveNotifyEmail)
			}

			// TOTP 双因素认证
			totp := user.Group("/totp")
			{
				totp.GET("/status", h.Totp.GetStatus)
				totp.GET("/verification-method", h.Totp.GetVerificationMethod)
				totp.POST("/send-code", h.Totp.SendVerifyCode)
				totp.POST("/setup", h.Totp.InitiateSetup)
				totp.POST("/enable", h.Totp.Enable)
				totp.POST("/disable", h.Totp.Disable)
				// 敏感操作二次验证：授予当前会话一段时间的 step-up 权限
				totp.POST("/step-up", h.Totp.StepUp)
			}

			passkeys := user.Group("/passkeys")
			{
				passkeys.GET("", h.Passkey.List)
				passkeys.POST("/register/begin", h.Passkey.BeginRegistration)
				passkeys.POST("/register/finish", h.Passkey.FinishRegistration)
				passkeys.PATCH("/:id", h.Passkey.Rename)
				passkeys.DELETE("/:id", h.Passkey.Delete)
			}
		}

		// Platform-owned Agent routes use JWT; key secrets never reach the client.
		if h.Agent != nil {
			a := authenticated.Group("/agent")
			a.Use(func(c *gin.Context) {
				if settingService != nil && !settingService.IsAgentEnabled(c.Request.Context()) {
					response.NotFound(c, "not found")
					c.Abort()
					return
				}
				c.Next()
			})
			a.GET("/info", h.Agent.Info)
			a.GET("/usage", panelRateLimiter.Heavy(), h.Agent.Usage)
			a.GET("/key-options", h.Agent.Options)
			a.GET("/capabilities", h.Agent.Capabilities)
			a.GET("/conversations", h.Agent.List)
			a.POST("/conversations", h.Agent.Create)
			a.POST("/conversations/manage", h.Agent.ManageConversations)
			a.GET("/conversations/:conversation_id", h.Agent.Detail)
			a.PATCH("/conversations/:conversation_id/config", h.Agent.Configure)
			a.POST("/conversations/:conversation_id/messages", h.Agent.Submit)
			a.POST("/conversations/:conversation_id/assets", h.Agent.Upload)
			a.GET("/runs/:run_id", h.Agent.GetRun)
			a.GET("/runs/:run_id/events", h.Agent.Events)
			a.POST("/runs/:run_id/cancel", h.Agent.Cancel)
			a.POST("/runs/:run_id/retry", h.Agent.Retry)
			a.POST("/runs/:run_id/recover-image", h.Agent.RecoverImage)
			a.POST("/runs/:run_id/answer", h.Agent.Answer)
			a.PUT("/work-plans/:plan_id/draft", h.Agent.SaveDraft)
			a.POST("/work-plans/:plan_id/grants", h.Agent.CreateGrant)
			a.DELETE("/grants/:grant_id", h.Agent.RevokeGrant)
			a.POST("/work-plans/:plan_id/review", h.Agent.ReviewWork)
			a.POST("/work-plans/:plan_id/submit", h.Agent.SubmitWork)
			a.GET("/assets/:asset_id", h.Agent.Asset)
			a.GET("/assets/:asset_id/meta", h.Agent.AssetMeta)
			a.GET("/assets/:asset_id/thumbnail", h.Agent.Thumbnail)
			a.DELETE("/assets/:asset_id", h.Agent.DeleteAsset)
		}

		// API Key管理
		keys := authenticated.Group("/keys")
		{
			keys.GET("", h.APIKey.List)
			keys.GET("/:id", h.APIKey.GetByID)
			keys.POST("", h.APIKey.Create)
			keys.PUT("/:id", h.APIKey.Update)
			keys.DELETE("/:id", h.APIKey.Delete)
		}
		batchKeys := authenticated.Group("/batch-keys")
		{
			batchKeys.GET("", h.APIKey.ListBatches)
			batchKeys.POST("", h.APIKey.CreateBatch)
			batchKeys.GET("/:batch_id", h.APIKey.GetBatch)
			batchKeys.PUT("/:batch_id", h.APIKey.UpdateBatch)
		}

		// 用户可用分组（非管理员接口）
		groups := authenticated.Group("/groups")
		{
			groups.GET("/available", h.APIKey.GetAvailableGroups)
			groups.GET("/rates", h.APIKey.GetUserGroupRates)
			groups.GET("/:id/models", h.Gateway.UserGroupModels)
		}

		hosted := authenticated.Group("/hosted-openai-accounts")
		hosted.Use(func(c *gin.Context) {
			if settingService != nil && settingService.HostedAccountsEnabled(c.Request.Context()) {
				c.Next()
				return
			}
			response.Forbidden(c, "账号托管尚未开放")
			c.Abort()
		})
		{
			hosted.GET("", h.HostedOpenAIAccounts.List)
			hosted.GET("/options", h.HostedOpenAIAccounts.Options)
			hosted.POST("/auth-url", h.HostedOpenAIAccounts.GenerateAuthURL)
			hosted.POST("", h.HostedOpenAIAccounts.Create)
			hosted.PUT("/:id", h.HostedOpenAIAccounts.Update)
			hosted.POST("/:id/schedulable", h.HostedOpenAIAccounts.SetSchedulable)
			hosted.POST("/:id/refresh-quota", h.HostedOpenAIAccounts.RefreshQuota)
			hosted.POST("/:id/reauthorize", h.HostedOpenAIAccounts.Reauthorize)
			hosted.DELETE("/:id", h.HostedOpenAIAccounts.Delete)
		}

		// 用户可用渠道（非管理员接口）
		channels := authenticated.Group("/channels")
		{
			channels.GET("/available", h.AvailableChannel.List)
		}

		// 使用记录（聚合统计属重查询，叠加更严格的按用户限流）
		usage := authenticated.Group("/usage")
		usage.Use(panelRateLimiter.Heavy())
		{
			usage.GET("", h.Usage.List)
			usage.GET("/errors", h.Usage.ListErrors)
			usage.GET("/errors/:id", h.Usage.GetErrorDetail)
			usage.GET("/:id", h.Usage.GetByID)
			usage.GET("/stats", h.Usage.Stats)
			// User dashboard endpoints
			usage.GET("/dashboard/stats", h.Usage.DashboardStats)
			usage.GET("/dashboard/trend", h.Usage.DashboardTrend)
			usage.GET("/dashboard/models", h.Usage.DashboardModels)
			usage.GET("/dashboard/snapshot-v2", h.Usage.DashboardSnapshotV2)
			usage.POST("/dashboard/api-keys-usage", h.Usage.DashboardAPIKeysUsage)
		}

		// 公告（用户可见）
		announcements := authenticated.Group("/announcements")
		{
			announcements.GET("", h.Announcement.List)
			announcements.POST("/:id/read", h.Announcement.MarkRead)
		}

		// 卡密兑换
		redeem := authenticated.Group("/redeem")
		{
			redeem.POST("", h.Redeem.Redeem)
			redeem.GET("/history", h.Redeem.GetHistory)
		}

		// 用户订阅
		subscriptions := authenticated.Group("/subscriptions")
		{
			subscriptions.GET("", h.Subscription.List)
			subscriptions.GET("/active", h.Subscription.GetActive)
			subscriptions.GET("/progress", h.Subscription.GetProgress)
			subscriptions.GET("/summary", h.Subscription.GetSummary)
		}

		// 用户抽奖
		lottery := authenticated.Group("/lottery")
		lottery.Use(func(c *gin.Context) {
			if settingService != nil && !settingService.IsLotteryEnabled(c.Request.Context()) {
				response.NotFound(c, "not found")
				c.Abort()
				return
			}
			c.Next()
		})
		{
			lottery.GET("/activity", h.Lottery.GetActivity)
			lottery.GET("/status", h.Lottery.GetStatus)
			lottery.POST("/draw", h.Lottery.Draw)
			lottery.GET("/records", h.Lottery.GetRecords)
			lottery.GET("/rewards", h.Lottery.GetRewards)
		}

		// 渠道监控（用户只读）
		monitors := authenticated.Group("/channel-monitors")
		{
			monitors.GET("", h.ChannelMonitor.List)
			monitors.GET("/:id/status", h.ChannelMonitor.GetStatus)
		}

		// V2 passive views require feature on + mode=v2.
		monitorV2 := authenticated.Group("/channel-monitor-v2")
		monitorV2.Use(panelRateLimiter.Heavy())
		monitorV2.Use(channelMonitorModeV2Guard(settingService))
		{
			monitorV2.GET("/dimensions", h.ChannelMonitorV2.Dimensions)
			monitorV2.GET("/snapshot", h.ChannelMonitorV2.Snapshot)
			monitorV2.GET("/models", h.ChannelMonitorV2.Models)
			monitorV2.GET("/matrix", h.ChannelMonitorV2.Matrix)
			monitorV2.GET("/errors", h.ChannelMonitorV2.Errors)
			monitorV2.GET("/users", h.ChannelMonitorV2.Users)
		}
	}
}
