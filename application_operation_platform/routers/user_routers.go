package routers

import (
	"application_operation_platform/api"
	//  "application_operation_platform/api/user_api"
	"application_operation_platform/middleware" // 导入新的鉴权中间件
	// "application_operation_platform/models"

	"github.com/gin-gonic/gin"
)

func UserRouters(r *gin.RouterGroup) {
	var app = api.APP.UserApi

	// 注释掉重复的OAuth路由，这些已经在oauth_auth_routers.go中定义
	// r.GET("/oauth/login", app.StartLogin) // oauth登录
	// r.GET("/oauth/callback", app.OAuthCallback) // oauth回调

	// 需要鉴权的路由，应用 OAuthAuthMiddleware
	// r.Use(middleware.OAuthAuthMiddleware())
	// {
		r.GET("/user/info", middleware.OAuthAuthMiddleware(), app.GetUserInfo) // 获取用户信息
		// r.GET("/oauth/logout", middleware.OAuthAuthMiddleware(), app.Logout) // oauth注销 - 已在oauth_auth_routers.go中定义
	// }

	// -----------------------------------------------------------------------
	// 以下为本地用户管理相关路由，由于第三方平台不存储用户信息，暂时注释掉
	/*
	r.POST("/login", middleware.BindJsonMiddleware[user_api2.LoginRequest], app.LoginView)
	// 管理员创建用户
	r.POST("/create", middleware.AdminMiddleware, middleware.BindJsonMiddleware[user_api2.CreateRequest], app.CreateView)
	// 用户列表
	r.GET("/users", middleware.AuthMiddleware, middleware.BindQueryMiddleware[user_api2.UserListRequest], app.UserListView)
	// 注销
	r.POST("/logout", app.LogoutView)
	// 删除用户
	r.DELETE("/users", middleware.AdminMiddleware, middleware.BindJsonMiddleware[models.IDListRequest], app.UserRemoveView)

	// 用户详情
	r.GET("/users/info", app.UserInfoView)
	*/
}
