package router

import (
	"beian_check_tool_server/internal/config"
	"beian_check_tool_server/internal/handler"
	"beian_check_tool_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	// 设置运行模式
	gin.SetMode(config.AppConfig.Server.Mode)

	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API 路由组
	api := r.Group("/api")
	{
		userHandler := handler.NewUserHandler()

		// 公开接口（无需认证）
		api.POST("/register", userHandler.Register)
		api.POST("/login/account", userHandler.Login)

		// 需要认证的接口
		auth := api.Group("")
		auth.Use(middleware.JWTAuth())
		{
			// 当前用户
			auth.GET("/currentUser", userHandler.GetCurrentUser)
			auth.POST("/login/outLogin", userHandler.Logout)
			auth.PUT("/user/password", userHandler.UpdatePassword)

			// 用户管理（需要管理员权限）
			admin := auth.Group("")
			admin.Use(middleware.RequireAdmin())
			{
				admin.GET("/users", userHandler.GetUserList)
				admin.GET("/users/:id", userHandler.GetUser)
				admin.POST("/users", userHandler.CreateUser)
				admin.PUT("/users/:id", userHandler.UpdateUser)
				admin.DELETE("/users/:id", userHandler.DeleteUser)
				admin.PUT("/users/:id/password", userHandler.ResetPassword)

				// 存活规则管理
				aliveRuleHandler := handler.NewAliveRuleHandler()
				admin.GET("/alive-rules", aliveRuleHandler.GetList)
				admin.GET("/alive-rules/enabled", aliveRuleHandler.GetAllEnabled)
				admin.GET("/alive-rules/:id", aliveRuleHandler.Get)
				admin.POST("/alive-rules", aliveRuleHandler.Create)
				admin.PUT("/alive-rules/:id", aliveRuleHandler.Update)
				admin.DELETE("/alive-rules/:id", aliveRuleHandler.Delete)
			}
		}
	}

	return r
}
