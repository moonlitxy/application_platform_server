package routers

import (
	"application_operation_platform/api"
	"application_operation_platform/middleware"

	"github.com/gin-gonic/gin"
)

func OAuthResourceRouters(g *gin.RouterGroup) {
	// 创建OAuth资源API实例
	oauthResourceApi := api.APP.OAuthResourceApi

	// OAuth资源代理路由组
	resourceGroup := g.Group("/resources")
	resourceGroup.Use(middleware.OAuthAuthMiddleware()) // 使用OAuth认证中间件
	{
		// 统计指标
		resourceGroup.GET("/indicators", oauthResourceApi.GetIndicators)
		
		// 研究报告
		resourceGroup.GET("/research-reports", oauthResourceApi.GetResearchReports)
		
		// 发明专利
		resourceGroup.GET("/patents", oauthResourceApi.GetPatents)
		
		// 软件著作权
		resourceGroup.GET("/software-copyrights", oauthResourceApi.GetSoftwareCopyrights)
		
		// 行业标准
		resourceGroup.GET("/industry-standards", oauthResourceApi.GetIndustryStandards)
		
		// 网站链接
		resourceGroup.GET("/website-links", oauthResourceApi.GetWebsiteLinks)
	}
}