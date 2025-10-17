package handlers

import (
	"fmt"
	"net/http"
	"oauth_server/data"
	"oauth_server/services"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: services.NewAuthService(),
	}
}

// Authorize 授权端点
func (h *AuthHandler) Authorize(c *gin.Context) {
	// 获取查询参数
	responseType := c.Query("response_type")
	clientID := c.Query("client_id")
	redirectURI := c.Query("redirect_uri")
	scope := c.Query("scope")
	state := c.Query("state")

	// 验证必需参数
	if responseType != "code" {
		h.renderError(c, "unsupported_response_type", "只支持授权码模式", redirectURI, state)
		return
	}

	if clientID == "" {
		h.renderError(c, "invalid_request", "缺少client_id参数", redirectURI, state)
		return
	}

	if redirectURI == "" {
		h.renderError(c, "invalid_request", "缺少redirect_uri参数", redirectURI, state)
		return
	}

	// 验证客户端
	client := data.GetClientByID(clientID)
	if client == nil || client.Status != "active" {
		h.renderError(c, "invalid_client", "无效的客户端", redirectURI, state)
		return
	}

	if client.RedirectURI != redirectURI {
		h.renderError(c, "invalid_request", "redirect_uri不匹配", redirectURI, state)
		return
	}

	// 检查是否已登录（这里简化处理，实际项目中应该使用session）
	// 由于这是测试环境，我们直接显示登录页面让用户选择
	h.RenderLoginPage(c, clientID, redirectURI, scope, state)

}

// Token 令牌端点
func (h *AuthHandler) Token(c *gin.Context) {
	// 获取请求参数，支持GET和POST
	var grantType, code, clientID, clientSecret, redirectURI string

	if c.Request.Method == "GET" {
		grantType = c.Query("grant_type")
		code = c.Query("code")
		clientID = c.Query("client_id")
		clientSecret = c.Query("client_secret")
		redirectURI = c.Query("redirect_uri")
	} else {
		grantType = c.PostForm("grant_type")
		code = c.PostForm("code")
		clientID = c.PostForm("client_id")
		clientSecret = c.PostForm("client_secret")
		redirectURI = c.PostForm("redirect_uri")
	}

	// 验证必需参数
	if grantType != "authorization_code" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "unsupported_grant_type",
			"error_description": "只支持authorization_code授权类型",
		})
		return
	}

	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "缺少code参数",
		})
		return
	}

	if clientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "缺少client_id参数",
		})
		return
	}

	if clientSecret == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "缺少client_secret参数",
		})
		return
	}

	if redirectURI == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "缺少redirect_uri参数",
		})
		return
	}

	// 交换令牌
	tokenResponse, err := h.authService.ExchangeCodeForToken(code, clientID, clientSecret, redirectURI)
	if err != nil {
		logrus.Errorf("令牌交换失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_grant",
			"error_description": err.Error(),
		})
		return
	}

	// 根据水利部标准，返回URL编码格式的令牌响应
	response := fmt.Sprintf("access_token=%s&expires_in=%d",
		tokenResponse.AccessToken, tokenResponse.ExpiresIn)
	c.String(http.StatusOK, response)
}

// UserInfo 用户信息端点
func (h *AuthHandler) UserInfo(c *gin.Context) {
	var tokenString string

	// 支持两种方式获取token：Authorization头或access_token参数
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		// 解析Bearer令牌
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_request",
				"error_description": "Authorization头格式错误",
			})
			return
		}
		tokenString = parts[1]
	} else {
		// 从URL参数获取access_token
		tokenString = c.Query("access_token")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_request",
				"error_description": "缺少access_token参数或Authorization头",
			})
			return
		}
	}

	// 获取用户信息
	userInfo, err := h.authService.GetUserInfo(tokenString)
	if err != nil {
		logrus.Errorf("获取用户信息失败: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":             "invalid_token",
			"error_description": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, userInfo)
}

// Login 登录处理
func (h *AuthHandler) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	clientID := c.PostForm("client_id")
	redirectURI := c.PostForm("redirect_uri")
	scope := c.PostForm("scope")
	state := c.PostForm("state")

	// 简单的用户名密码验证（实际项目中应该使用数据库验证）
	user := data.GetUserByUsername(username)
	if user == nil || user.Status != "active" {
		h.renderLoginPage(c, clientID, redirectURI, scope, state, "用户名或密码错误")
		return
	}

	// 验证客户端和redirectURI
	client := data.GetClientByID(clientID)
	if client == nil || client.Status != "active" {
		h.renderLoginPage(c, clientID, redirectURI, scope, state, "无效的客户端")
		return
	}
	if client.RedirectURI != redirectURI {
		h.renderLoginPage(c, clientID, redirectURI, scope, state, "redirect_uri不匹配")
		return
	}

	// 这里应该验证密码，为了演示，我们使用简单的密码
	expectedPassword := "123456" // 实际项目中应该从数据库获取加密后的密码
	if password != expectedPassword {
		h.renderLoginPage(c, clientID, redirectURI, scope, state, "用户名或密码错误")
		return
	}

	// 生成授权码
	authCode, err := h.authService.GenerateAuthCode(clientID, user.ID, redirectURI, scope)
	if err != nil {
		logrus.Errorf("生成授权码失败: %v", err)
		h.renderLoginPage(c, clientID, redirectURI, scope, state, "服务器内部错误")
		return
	}

	// 重定向到客户端
	redirectURL := redirectURI + "?code=" + authCode
	if state != "" {
		redirectURL += "&state=" + state
	}

	logrus.Infof("授权成功: 用户 %s, 客户端 %s, 授权码 %s, 重定向URL: %s", user.ID, clientID, authCode, redirectURL)
	c.Redirect(http.StatusFound, redirectURL)
}

// CleanupExpiredTokens 清理过期令牌
func (h *AuthHandler) CleanupExpiredTokens() {
	h.authService.CleanupExpiredTokens()
}

// RenderLoginPage 渲染登录页面
func (h *AuthHandler) RenderLoginPage(c *gin.Context, clientID, redirectURI, scope, state string, errorMsg ...string) {
	client := data.GetClientByID(clientID)
	clientName := "未知应用"
	if client != nil {
		clientName = client.Name
	}

	c.HTML(http.StatusOK, "login.html", gin.H{
		"ClientName":  clientName,
		"ClientID":    clientID,
		"RedirectURI": redirectURI,
		"Scope":       scope,
		"State":       state,
		"ErrorMsg":    strings.Join(errorMsg, ""),
	})
}

// Logout 登出端点
func (h *AuthHandler) Logout(c *gin.Context) {
	// 获取service参数（重定向地址）
	service := c.Query("service")
	
	// 清理服务器端会话（这里简化处理）
	// TODO: 实际项目中应该清理用户的所有访问令牌
	
	logrus.Info("用户登出")
	
	// 如果有service参数，重定向到指定地址
	if service != "" {
		c.Redirect(http.StatusFound, service)
		return
	}
	
	// 否则重定向到首页或登录页
	c.Redirect(http.StatusFound, "/")
}

// renderLoginPage 渲染登录页面（内部方法）
func (h *AuthHandler) renderLoginPage(c *gin.Context, clientID, redirectURI, scope, state string, errorMsg ...string) {
	h.RenderLoginPage(c, clientID, redirectURI, scope, state, errorMsg...)
}

// renderError 渲染错误页面
func (h *AuthHandler) renderError(c *gin.Context, error, description, redirectURI, state string) {
	if redirectURI != "" {
		// 重定向到客户端并传递错误信息
		redirectURL := redirectURI + "?error=" + error + "&error_description=" + description
		if state != "" {
			redirectURL += "&state=" + state
		}
		c.Redirect(http.StatusFound, redirectURL)
		return
	}

	// 显示错误页面
	c.HTML(http.StatusBadRequest, "error.html", gin.H{
		"Error":       error,
		"Description": description,
	})
}
