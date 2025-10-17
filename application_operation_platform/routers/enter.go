package routers

import (
	"application_operation_platform/global"
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/gin-gonic/gin"

	_ "application_operation_platform/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Run() {
	sys := global.Config.System
	gin.SetMode(sys.Mode)
	router := gin.Default()

	//router.Static("uploads", "uploads")

	// Swagger UI 路由
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 测试
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	g := router.Group("/server")
	// 暂时移除旧的中间件引用，后续根据OAuth认证流程重新评估
	// g.Use(middleware2.LogMiddleware, middleware2.AuthMiddleware) // 日志中间件 认证中间件
	// g.Use(middleware2.AdminMiddleware)                           // 管理员中间件

	// 公开路由（无需认证）
	publicGroup := g.Group("")
	{
		DirectoryRouter(publicGroup)
		CaptchaRouters(publicGroup)
		OAuthAuthRouters(publicGroup) // OAuth认证路由（公开）
	}

	// 需要认证的路由
	authGroup := g.Group("")
	// authGroup.Use(middleware.OAuthAuthMiddleware()) // 暂时注释掉，避免循环依赖
	{
		UserRouters(authGroup)
		LogRouters(authGroup)
		ShowProductRouters(authGroup)
		OAuthClientRouters(authGroup)
		OAuthResourceRouters(authGroup) // 添加OAuth资源路由
	}


	logrus.Infof("web addr %s", sys.WebAddr)
	err := router.Run(sys.WebAddr)
	if err != nil {
		logrus.Fatalf("server run failed: %v", err)
	}
}
