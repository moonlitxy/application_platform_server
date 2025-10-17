package routers

import (
	"application_operation_platform/api"
	"application_operation_platform/middleware"

	"github.com/gin-gonic/gin"
)

func OAuthClientRouters(r *gin.RouterGroup) {
	var app = api.APP.OAuthApi

	// OAuth客户端管理路由
	oauthGroup := r.Group("/oauth")
	{
		// 获取OAuth客户端列表
		oauthGroup.GET("/clients", app.GetOAuthClients)
		
		// 创建OAuth客户端
		oauthGroup.POST("/clients", middleware.OAuthAuthMiddleware(), app.CreateOAuthClient)
		
		// 获取OAuth客户端详情
		oauthGroup.GET("/clients/:id", app.GetOAuthClientDetail)
		
		// 更新OAuth客户端
		oauthGroup.PUT("/clients/:id", middleware.OAuthAuthMiddleware(), app.UpdateOAuthClient)
		
		// 删除OAuth客户端
		oauthGroup.DELETE("/clients/:id", middleware.OAuthAuthMiddleware(), app.DeleteOAuthClient)
		
		// 切换OAuth客户端状态
		oauthGroup.PATCH("/clients/:id/status", middleware.OAuthAuthMiddleware(), app.ToggleOAuthClientStatus)
	}
}