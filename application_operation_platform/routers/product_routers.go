package routers

import (
	"application_operation_platform/api"

	"github.com/gin-gonic/gin"
)

// 产品展示路由
func ShowProductRouters(r *gin.RouterGroup) {
	var app = api.APP.ProductApi

	r.GET("/indicators", app.GetIndicators) // 查询统计指标

	r.GET("/researchReport", app.GetResearchReportList) // 研究报告

	r.GET("/patentSoftware", app.GetPatentList) // 发明专利

	r.GET("/softwareCopyright", app.GetSoftwareCopyrightList) // 软件著作

	r.GET("/industryStandard", app.GetIndustryStandardList) // 行业标准

	r.GET("/website_links", app.GetWebsiteLinkList) // 获取网站链接列表

}
