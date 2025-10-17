package oauth_api

import (
	"application_operation_platform/utilsTools/res"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type OAuthResourceApi struct{}

// OAuth服务器配置
const (
	OAuthServerURL = "http://localhost:9094" // 注意端口是9094
)

// GetIndicators 获取统计指标
func (o *OAuthResourceApi) GetIndicators(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 请求授权服务器
	url := fmt.Sprintf("%s/api/v1/indicators", OAuthServerURL)
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取统计指标失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// GetResearchReports 获取研究报告列表
func (o *OAuthResourceApi) GetResearchReports(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 获取分页参数
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	search := c.Query("search")

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/research-reports?page=%s&size=%s", OAuthServerURL, page, size)
	if search != "" {
		url += "&search=" + search
	}

	// 请求授权服务器
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取研究报告失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// GetPatents 获取发明专利列表
func (o *OAuthResourceApi) GetPatents(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 获取分页参数
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	search := c.Query("search")

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/patents?page=%s&size=%s", OAuthServerURL, page, size)
	if search != "" {
		url += "&search=" + search
	}

	// 请求授权服务器
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取发明专利失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// GetSoftwareCopyrights 获取软件著作权列表
func (o *OAuthResourceApi) GetSoftwareCopyrights(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 获取分页参数
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	search := c.Query("search")

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/software-copyrights?page=%s&size=%s", OAuthServerURL, page, size)
	if search != "" {
		url += "&search=" + search
	}

	// 请求授权服务器
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取软件著作权失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// GetIndustryStandards 获取行业标准列表
func (o *OAuthResourceApi) GetIndustryStandards(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 获取分页参数
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	search := c.Query("search")

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/industry-standards?page=%s&size=%s", OAuthServerURL, page, size)
	if search != "" {
		url += "&search=" + search
	}

	// 请求授权服务器
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取行业标准失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// GetWebsiteLinks 获取网站链接列表
func (o *OAuthResourceApi) GetWebsiteLinks(c *gin.Context) {
	// 获取访问令牌
	token := getAccessTokenFromSession(c)
	if token == "" {
		res.FailWithMsg("未授权，请先登录", c)
		return
	}

	// 获取分页参数
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	search := c.Query("search")

	// 构建请求URL
	url := fmt.Sprintf("%s/api/v1/website-links?page=%s&size=%s", OAuthServerURL, page, size)
	if search != "" {
		url += "&search=" + search
	}

	// 请求授权服务器
	data, err := makeAuthorizedRequest(url, token)
	if err != nil {
		res.FailWithMsg("获取网站链接失败: "+err.Error(), c)
		return
	}

	res.OkWithData(data, c)
}

// getAccessTokenFromSession 从会话中获取访问令牌
func getAccessTokenFromSession(c *gin.Context) string {
	// 从Cookie中获取访问令牌
	token, err := c.Cookie("access_token")
	if err != nil {
		return ""
	}
	return token
}

// makeAuthorizedRequest 发起带授权的HTTP请求
func makeAuthorizedRequest(url, token string) (interface{}, error) {
	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置授权头
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析JSON响应
	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return result, nil
}