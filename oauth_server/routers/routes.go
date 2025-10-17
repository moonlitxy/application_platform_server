package routers

import (
	"oauth_server/config"
	"oauth_server/handlers"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func StartServer() {
	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建路由器
	router := gin.Default()

	// 设置HTML模板
	router.LoadHTMLGlob("templates/*")

	// 设置静态文件
	router.Static("/static", "./static")

	// 创建处理器
	authHandler := handlers.NewAuthHandler()
	resourceHandler := handlers.NewResourceHandler()

	// 设置路由
	setupRoutes(router, authHandler, resourceHandler)

	// 启动定时清理任务
	go startCleanupTask(authHandler)

	// 启动服务器
	addr := config.AppConfig.Server.Host + ":" + config.AppConfig.Server.Port
	logrus.Infof("OAuth服务器启动在: http://%s", addr)

	if err := router.Run(addr); err != nil {
		logrus.Fatalf("服务器启动失败: %v", err)
	}
}

func setupRoutes(router *gin.Engine, authHandler *handlers.AuthHandler, resourceHandler *handlers.ResourceHandler) {
	// OAuth2.0 标准端点
	oauth := router.Group("/oauth")
	{
		oauth.GET("/authorize", authHandler.Authorize)
		oauth.GET("/token", authHandler.Token)      // 支持GET请求
		oauth.POST("/token", authHandler.Token)     // 支持POST请求
		oauth.GET("/userinfo", authHandler.UserInfo) // 标准用户信息端点
		oauth.GET("/logout", authHandler.Logout)    // 登出端点
	}

	// 兼容旧版端点
	router.GET("/oauth/accessToken", authHandler.Token)  // 兼容旧版GET请求
	router.POST("/oauth/accessToken", authHandler.Token) // 兼容旧版POST请求
	router.GET("/oauth/profile", authHandler.UserInfo)   // 兼容旧版profile端点

	// 资源API端点
	api := router.Group("/api/v1")
	{
		api.GET("/indicators", resourceHandler.GetIndicators)
		api.GET("/research-reports", resourceHandler.GetResearchReports)
		api.GET("/patents", resourceHandler.GetPatents)
		api.GET("/software-copyrights", resourceHandler.GetSoftwareCopyrights)
		api.GET("/industry-standards", resourceHandler.GetIndustryStandards)
		api.GET("/website-links", resourceHandler.GetWebsiteLinks)
	}

	// 登录页面
	router.GET("/login", func(c *gin.Context) {
		clientID := c.Query("client_id")
		redirectURI := c.Query("redirect_uri")
		scope := c.Query("scope")
		state := c.Query("state")

		authHandler.RenderLoginPage(c, clientID, redirectURI, scope, state)
	})
	router.POST("/login", authHandler.Login)

	// 调试端点
	debug := router.Group("/debug")
	{
		debug.GET("/users", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"users": []gin.H{
					{"id": "1001", "username": "admin", "password": "123456", "display_name": "系统管理员"},
					{"id": "1002", "username": "zhangsan", "password": "123456", "display_name": "张三"},
					{"id": "1003", "username": "lisi", "password": "123456", "display_name": "李四"},
					{"id": "1004", "username": "wangwu", "password": "123456", "display_name": "王五"},
					{"id": "1005", "username": "zhaoliu", "password": "123456", "display_name": "赵六"},
				},
			})
		})

        debug.GET("/clients", func(c *gin.Context) {
            c.JSON(200, gin.H{
                "clients": []gin.H{
                    {"client_id": "10000", "client_secret": "22222", "name": "应用运营平台", "redirect_uri": "https://mos.zhizhangyi.com/server/oauth/callback"},
                    {"client_id": "10001", "client_secret": "33333", "name": "测试应用", "redirect_uri": "http://localhost:5173/callback"},
                    {"client_id": "10002", "client_secret": "44444", "name": "移动应用", "redirect_uri": "com.example.app://callback"},
                },
            })
        })
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	// 首页
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"Title": "OAuth 2.0 授权服务器",
		})
	})
}

func startCleanupTask(authHandler *handlers.AuthHandler) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		authHandler.CleanupExpiredTokens()
		logrus.Debug("清理过期令牌完成")
	}
}
