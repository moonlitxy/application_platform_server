package oauth_api

import (
	"application_operation_platform/utilsTools/res"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type OAuthClientApi struct{}

// OAuthClient OAuth客户端结构体
type OAuthClient struct {
	ID          int    `json:"id"`
	ClientID    string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	RedirectURI string `json:"redirect_uri"`
	Status      int    `json:"status"` // 1: active, 0: inactive
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// GetOAuthClients 获取OAuth客户端列表
func (o *OAuthClientApi) GetOAuthClients(c *gin.Context) {
	// 模拟OAuth客户端数据（实际项目中应从数据库获取）
	clients := []OAuthClient{
		{
			ID:          1,
			ClientID:    "10000",
			ClientSecret: "22222",
			Name:        "应用运营平台",
			Description: "主要的应用运营管理平台",
			Domain:      "mos.zhizhangyi.com",
			RedirectURI: "https://mos.zhizhangyi.com/server/oauth/callback",
			Status:      1,
			CreatedAt:   "2024-01-01 10:00:00",
			UpdatedAt:   "2024-01-01 10:00:00",
		},
		{
			ID:          2,
			ClientID:    "10001",
			ClientSecret: "33333",
			Name:        "测试应用",
			Description: "用于开发测试的应用",
			Domain:      "localhost",
			RedirectURI: "http://localhost:5173/callback",
			Status:      1,
			CreatedAt:   "2024-01-02 10:00:00",
			UpdatedAt:   "2024-01-02 10:00:00",
		},
		{
			ID:          3,
			ClientID:    "10002",
			ClientSecret: "44444",
			Name:        "移动应用",
			Description: "移动端应用客户端",
			Domain:      "mobile.app",
			RedirectURI: "com.example.app://callback",
			Status:      0,
			CreatedAt:   "2024-01-03 10:00:00",
			UpdatedAt:   "2024-01-03 10:00:00",
		},
	}

	res.OkWithData(clients, c)
}

// CreateOAuthClient 创建OAuth客户端
func (o *OAuthClientApi) CreateOAuthClient(c *gin.Context) {
	var req struct {
		ClientID    string `json:"client_id" binding:"required"`
		ClientSecret string `json:"client_secret" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Domain      string `json:"domain" binding:"required"`
		RedirectURI string `json:"redirect_uri" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithMsg("参数错误: "+err.Error(), c)
		return
	}

	// 模拟创建OAuth客户端（实际项目中应保存到数据库）
	newClient := OAuthClient{
		ID:          int(time.Now().Unix() % 10000), // 简单的ID生成
		ClientID:    req.ClientID,
		ClientSecret: req.ClientSecret,
		Name:        req.Name,
		Description: req.Description,
		Domain:      req.Domain,
		RedirectURI: req.RedirectURI,
		Status:      1, // 默认激活
		CreatedAt:   time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt:   time.Now().Format("2006-01-02 15:04:05"),
	}

	res.OkWithData(newClient, c)
}

// UpdateOAuthClient 更新OAuth客户端
func (o *OAuthClientApi) UpdateOAuthClient(c *gin.Context) {
	clientIDStr := c.Param("id")
	clientID, err := strconv.Atoi(clientIDStr)
	if err != nil {
		res.FailWithMsg("无效的客户端ID", c)
		return
	}

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Domain      string `json:"domain"`
		RedirectURI string `json:"redirect_uri"`
		Status      int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithMsg("参数错误: "+err.Error(), c)
		return
	}

	// 模拟更新OAuth客户端（实际项目中应更新数据库）
	updatedClient := OAuthClient{
		ID:          clientID,
		Name:        req.Name,
		Description: req.Description,
		Domain:      req.Domain,
		RedirectURI: req.RedirectURI,
		Status:      req.Status,
		UpdatedAt:   time.Now().Format("2006-01-02 15:04:05"),
	}

	res.OkWithData(updatedClient, c)
}

// DeleteOAuthClient 删除OAuth客户端
func (o *OAuthClientApi) DeleteOAuthClient(c *gin.Context) {
	clientIDStr := c.Param("id")
	_, err := strconv.Atoi(clientIDStr)
	if err != nil {
		res.FailWithMsg("无效的客户端ID", c)
		return
	}

	// 模拟删除OAuth客户端（实际项目中应从数据库删除）
	res.OkWithMsg("OAuth客户端删除成功", c)
}

// GetOAuthClientDetail 获取OAuth客户端详情
func (o *OAuthClientApi) GetOAuthClientDetail(c *gin.Context) {
	clientIDStr := c.Param("id")
	clientID, err := strconv.Atoi(clientIDStr)
	if err != nil {
		res.FailWithMsg("无效的客户端ID", c)
		return
	}

	// 模拟获取OAuth客户端详情（实际项目中应从数据库查询）
	client := OAuthClient{
		ID:          clientID,
		ClientID:    "10000",
		ClientSecret: "22222",
		Name:        "应用运营平台",
		Description: "主要的应用运营管理平台",
		Domain:      "mos.zhizhangyi.com",
		RedirectURI: "https://mos.zhizhangyi.com/server/oauth/callback",
		Status:      1,
		CreatedAt:   "2024-01-01 10:00:00",
		UpdatedAt:   "2024-01-01 10:00:00",
	}

	res.OkWithData(client, c)
}

// ToggleOAuthClientStatus 切换OAuth客户端状态
func (o *OAuthClientApi) ToggleOAuthClientStatus(c *gin.Context) {
	clientIDStr := c.Param("id")
	_, err := strconv.Atoi(clientIDStr)
	if err != nil {
		res.FailWithMsg("无效的客户端ID", c)
		return
	}

	var req struct {
		Status int `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithMsg("参数错误: "+err.Error(), c)
		return
	}

	// 模拟切换状态（实际项目中应更新数据库）
	statusText := "禁用"
	if req.Status == 1 {
		statusText = "启用"
	}

	res.OkWithMsg("OAuth客户端"+statusText+"成功", c)
}