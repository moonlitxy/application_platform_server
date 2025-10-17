package oauth_api

import (
	"application_operation_platform/utilsTools/res"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type OAuthAuthApi struct{}

// OAuth配置
const (
	ClientID     = "application_operation_platform"
	ClientSecret = "your_client_secret_here"
	RedirectURI  = "http://localhost:8082/oauth/callback"
	AuthURL      = "http://localhost:9094/oauth/authorize"
	TokenURL     = "http://localhost:9094/oauth/token"
	UserInfoURL  = "http://localhost:9094/oauth/userinfo"
	LogoutURL    = "http://localhost:9094/oauth/logout"
)

// Login 发起OAuth授权
func (o *OAuthAuthApi) Login(c *gin.Context) {
	// 生成随机state参数防止CSRF攻击
	state := generateRandomState()
	
	// 将state存储到session中
	c.SetCookie("oauth_state", state, 600, "/", "", false, true) // 10分钟有效期
	
	// 构建授权URL
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", ClientID)
	params.Set("redirect_uri", RedirectURI)
	params.Set("state", state)
	params.Set("scope", "read write")
	
	authURL := fmt.Sprintf("%s?%s", AuthURL, params.Encode())
	
	logrus.Infof("重定向到授权服务器: %s", authURL)
	
	// 重定向到授权服务器
	c.Redirect(http.StatusFound, authURL)
}

// Callback 处理OAuth授权回调
func (o *OAuthAuthApi) Callback(c *gin.Context) {
	// 获取授权码和state
	code := c.Query("code")
	state := c.Query("state")
	errorParam := c.Query("error")
	
	// 检查是否有错误
	if errorParam != "" {
		errorDesc := c.Query("error_description")
		logrus.Errorf("OAuth授权失败: %s - %s", errorParam, errorDesc)
		res.FailWithMsg("授权失败: "+errorDesc, c)
		return
	}
	
	// 验证state参数
	storedState, err := c.Cookie("oauth_state")
	if err != nil || storedState != state {
		logrus.Error("State参数验证失败")
		res.FailWithMsg("授权验证失败", c)
		return
	}
	
	// 清除state cookie
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)
	
	if code == "" {
		logrus.Error("未收到授权码")
		res.FailWithMsg("授权失败，未收到授权码", c)
		return
	}
	
	// 用授权码换取访问令牌
	token, err := o.exchangeCodeForToken(code)
	if err != nil {
		logrus.Errorf("获取访问令牌失败: %v", err)
		res.FailWithMsg("获取访问令牌失败: "+err.Error(), c)
		return
	}
	
	// 获取用户信息
	userInfo, err := o.getUserInfo(token.AccessToken)
	if err != nil {
		logrus.Errorf("获取用户信息失败: %v", err)
		res.FailWithMsg("获取用户信息失败: "+err.Error(), c)
		return
	}
	
	// 存储访问令牌到Cookie
	c.SetCookie("access_token", token.AccessToken, token.ExpiresIn, "/", "", false, true)
	c.SetCookie("user_info", userInfo.Username, token.ExpiresIn, "/", "", false, false)
	
	logrus.Infof("用户 %s 授权成功", userInfo.Username)
	
	// 重定向到前端页面
	c.Redirect(http.StatusFound, "/")
}

// Logout 登出
func (o *OAuthAuthApi) Logout(c *gin.Context) {
	// 清除本地Cookie
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("user_info", "", -1, "/", "", false, false)
	
	// 构建登出URL
	logoutURL := fmt.Sprintf("%s?service=%s", LogoutURL, url.QueryEscape("http://localhost:8082/"))
	
	logrus.Info("用户登出")
	
	// 重定向到授权服务器登出
	c.Redirect(http.StatusFound, logoutURL)
}

// GetUserInfo 获取当前用户信息
func (o *OAuthAuthApi) GetUserInfo(c *gin.Context) {
	// 从Cookie获取用户信息
	username, err := c.Cookie("user_info")
	if err != nil {
		res.FailWithMsg("未登录", c)
		return
	}
	
	res.OkWithData(gin.H{
		"username": username,
		"logged_in": true,
	}, c)
}

// TokenInfo 访问令牌信息结构
type TokenInfo struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// UserInfo 用户信息结构
type UserInfo struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

// exchangeCodeForToken 用授权码换取访问令牌
func (o *OAuthAuthApi) exchangeCodeForToken(code string) (*TokenInfo, error) {
	// 构建请求参数
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", ClientID)
	data.Set("client_secret", ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", RedirectURI)
	
	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	// 创建请求
	req, err := http.NewRequest("POST", TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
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
	
	// 解析响应
	var token TokenInfo
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("解析令牌响应失败: %v", err)
	}
	
	return &token, nil
}

// getUserInfo 获取用户信息
func (o *OAuthAuthApi) getUserInfo(accessToken string) (*UserInfo, error) {
	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	// 创建请求
	req, err := http.NewRequest("GET", UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	// 设置授权头
	req.Header.Set("Authorization", "Bearer "+accessToken)
	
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
	
	// 解析响应
	var userInfo UserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %v", err)
	}
	
	return &userInfo, nil
}

// generateRandomState 生成随机state参数
func generateRandomState() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}