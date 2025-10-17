package routers

import (
	"application_operation_platform/api"

	"github.com/gin-gonic/gin"
)

func OAuthAuthRouters(g *gin.RouterGroup) {
	// 创建OAuth认证API实例
	oauthAuthApi := api.APP.OAuthAuthApi

	// OAuth认证路由组（公开路由，无需认证）
	oauthGroup := g.Group("/oauth")
	{
		// 发起授权登录
		oauthGroup.GET("/login", oauthAuthApi.Login)
		
		// 授权回调
		oauthGroup.GET("/callback", oauthAuthApi.Callback)
		
		// 登出
		oauthGroup.GET("/logout", oauthAuthApi.Logout)
		
		// 获取用户信息（需要登录后访问）
		oauthGroup.GET("/userinfo", oauthAuthApi.GetUserInfo)
	}
}