package handlers

import (
	"net/http"
	"oauth_server/data"
	"oauth_server/models"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ResourceHandler struct{}

func NewResourceHandler() *ResourceHandler {
	return &ResourceHandler{}
}

// GetIndicators 获取统计指标
func (h *ResourceHandler) GetIndicators(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	indicators := data.GetIndicators()
	
	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    indicators,
	})
}

// GetResearchReports 获取研究报告列表
func (h *ResourceHandler) GetResearchReports(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	// 获取分页参数
	pagination := h.getPaginationParams(c)
	
	// 获取所有数据
	allReports := data.GetMockResearchReports()
	
	// 过滤搜索
	filteredReports := h.filterResearchReports(allReports, pagination.Search)
	
	// 分页处理
	total := len(filteredReports)
	start := (pagination.Page - 1) * pagination.Size
	end := start + pagination.Size
	
	if start >= total {
		filteredReports = []models.ResearchReport{}
	} else {
		if end > total {
			end = total
		}
		filteredReports = filteredReports[start:end]
	}

	response := models.PaginationResponse{
		List:  filteredReports,
		Total: int64(total),
		Page:  pagination.Page,
		Size:  pagination.Size,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    response,
	})
}

// GetPatents 获取发明专利列表
func (h *ResourceHandler) GetPatents(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	// 获取分页参数
	pagination := h.getPaginationParams(c)
	
	// 获取所有数据
	allPatents := data.GetMockPatents()
	
	// 过滤搜索
	filteredPatents := h.filterPatents(allPatents, pagination.Search)
	
	// 分页处理
	total := len(filteredPatents)
	start := (pagination.Page - 1) * pagination.Size
	end := start + pagination.Size
	
	if start >= total {
		filteredPatents = []models.Patent{}
	} else {
		if end > total {
			end = total
		}
		filteredPatents = filteredPatents[start:end]
	}

	response := models.PaginationResponse{
		List:  filteredPatents,
		Total: int64(total),
		Page:  pagination.Page,
		Size:  pagination.Size,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    response,
	})
}

// GetSoftwareCopyrights 获取软件著作权列表
func (h *ResourceHandler) GetSoftwareCopyrights(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	// 获取分页参数
	pagination := h.getPaginationParams(c)
	
	// 获取所有数据
	allCopyrights := data.GetMockSoftwareCopyrights()
	
	// 过滤搜索
	filteredCopyrights := h.filterSoftwareCopyrights(allCopyrights, pagination.Search)
	
	// 分页处理
	total := len(filteredCopyrights)
	start := (pagination.Page - 1) * pagination.Size
	end := start + pagination.Size
	
	if start >= total {
		filteredCopyrights = []models.SoftwareCopyright{}
	} else {
		if end > total {
			end = total
		}
		filteredCopyrights = filteredCopyrights[start:end]
	}

	response := models.PaginationResponse{
		List:  filteredCopyrights,
		Total: int64(total),
		Page:  pagination.Page,
		Size:  pagination.Size,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    response,
	})
}

// GetIndustryStandards 获取行业标准列表
func (h *ResourceHandler) GetIndustryStandards(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	// 获取分页参数
	pagination := h.getPaginationParams(c)
	
	// 获取所有数据
	allStandards := data.GetMockIndustryStandards()
	
	// 过滤搜索
	filteredStandards := h.filterIndustryStandards(allStandards, pagination.Search)
	
	// 分页处理
	total := len(filteredStandards)
	start := (pagination.Page - 1) * pagination.Size
	end := start + pagination.Size
	
	if start >= total {
		filteredStandards = []models.IndustryStandard{}
	} else {
		if end > total {
			end = total
		}
		filteredStandards = filteredStandards[start:end]
	}

	response := models.PaginationResponse{
		List:  filteredStandards,
		Total: int64(total),
		Page:  pagination.Page,
		Size:  pagination.Size,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    response,
	})
}

// GetWebsiteLinks 获取网站链接列表
func (h *ResourceHandler) GetWebsiteLinks(c *gin.Context) {
	// 验证访问令牌
	if !h.validateToken(c) {
		return
	}

	// 获取分页参数
	pagination := h.getPaginationParams(c)
	
	// 获取所有数据
	allLinks := data.GetMockWebsiteLinks()
	
	// 过滤搜索
	filteredLinks := h.filterWebsiteLinks(allLinks, pagination.Search)
	
	// 分页处理
	total := len(filteredLinks)
	start := (pagination.Page - 1) * pagination.Size
	end := start + pagination.Size
	
	if start >= total {
		filteredLinks = []models.WebsiteLink{}
	} else {
		if end > total {
			end = total
		}
		filteredLinks = filteredLinks[start:end]
	}

	response := models.PaginationResponse{
		List:  filteredLinks,
		Total: int64(total),
		Page:  pagination.Page,
		Size:  pagination.Size,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Code:    200,
		Message: "success",
		Data:    response,
	})
}

// validateToken 验证访问令牌
func (h *ResourceHandler) validateToken(c *gin.Context) bool {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Code:    401,
			Message: "缺少访问令牌",
			Data:    nil,
		})
		return false
	}

	// 检查Bearer格式
	if !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Code:    401,
			Message: "令牌格式错误",
			Data:    nil,
		})
		return false
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	
	// 验证令牌有效性（这里简化处理，实际应该查询数据库）
	if token == "" {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Code:    401,
			Message: "无效的访问令牌",
			Data:    nil,
		})
		return false
	}

	// TODO: 实际项目中应该验证令牌是否存在且未过期
	logrus.Debugf("验证令牌: %s", token)
	
	return true
}

// getPaginationParams 获取分页参数
func (h *ResourceHandler) getPaginationParams(c *gin.Context) models.PaginationRequest {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	return models.PaginationRequest{
		Page:   page,
		Size:   size,
		Search: search,
	}
}

// 过滤函数
func (h *ResourceHandler) filterResearchReports(reports []models.ResearchReport, search string) []models.ResearchReport {
	if search == "" {
		return reports
	}
	
	var filtered []models.ResearchReport
	search = strings.ToLower(search)
	
	for _, report := range reports {
		if strings.Contains(strings.ToLower(report.Title), search) ||
		   strings.Contains(strings.ToLower(report.Author), search) ||
		   strings.Contains(strings.ToLower(report.Institution), search) {
			filtered = append(filtered, report)
		}
	}
	
	return filtered
}

func (h *ResourceHandler) filterPatents(patents []models.Patent, search string) []models.Patent {
	if search == "" {
		return patents
	}
	
	var filtered []models.Patent
	search = strings.ToLower(search)
	
	for _, patent := range patents {
		if strings.Contains(strings.ToLower(patent.Title), search) ||
		   strings.Contains(strings.ToLower(patent.PatentNumber), search) ||
		   strings.Contains(strings.ToLower(patent.Applicant), search) {
			filtered = append(filtered, patent)
		}
	}
	
	return filtered
}

func (h *ResourceHandler) filterSoftwareCopyrights(copyrights []models.SoftwareCopyright, search string) []models.SoftwareCopyright {
	if search == "" {
		return copyrights
	}
	
	var filtered []models.SoftwareCopyright
	search = strings.ToLower(search)
	
	for _, copyright := range copyrights {
		if strings.Contains(strings.ToLower(copyright.SoftwareName), search) ||
		   strings.Contains(strings.ToLower(copyright.RegistrationNumber), search) ||
		   strings.Contains(strings.ToLower(copyright.CopyrightOwner), search) {
			filtered = append(filtered, copyright)
		}
	}
	
	return filtered
}

func (h *ResourceHandler) filterIndustryStandards(standards []models.IndustryStandard, search string) []models.IndustryStandard {
	if search == "" {
		return standards
	}
	
	var filtered []models.IndustryStandard
	search = strings.ToLower(search)
	
	for _, standard := range standards {
		if strings.Contains(strings.ToLower(standard.StandardName), search) ||
		   strings.Contains(strings.ToLower(standard.StandardNumber), search) ||
		   strings.Contains(strings.ToLower(standard.Organization), search) {
			filtered = append(filtered, standard)
		}
	}
	
	return filtered
}

func (h *ResourceHandler) filterWebsiteLinks(links []models.WebsiteLink, search string) []models.WebsiteLink {
	if search == "" {
		return links
	}
	
	var filtered []models.WebsiteLink
	search = strings.ToLower(search)
	
	for _, link := range links {
		if strings.Contains(strings.ToLower(link.Title), search) ||
		   strings.Contains(strings.ToLower(link.Category), search) ||
		   strings.Contains(strings.ToLower(link.Description), search) {
			filtered = append(filtered, link)
		}
	}
	
	return filtered
}