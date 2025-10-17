package oauth_service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"application_operation_platform/global"
	"application_operation_platform/models"
)

func GetAuthorizationURL(state string) string {
	return fmt.Sprintf(
		"%s/authorize?response_type=code&client_id=%s&redirect_uri=%s&state=%s",
		global.Config.OAuth.BaseURL,
		global.Config.OAuth.ClientID,
		url.QueryEscape(global.Config.OAuth.RedirectURL),
		state,
	)
}

func ExchangeCodeForToken(code string) (string, error) {
	// 构建POST请求体
	data := url.Values{}
	data.Set("client_id", global.Config.OAuth.ClientID)
	data.Set("client_secret", global.Config.OAuth.ClientSecret)
	data.Set("redirect_uri", global.Config.OAuth.RedirectURL)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)

	tokenURL := fmt.Sprintf("%s/accessToken", global.Config.OAuth.BaseURL)

	global.Log.Infof("ExchangeCodeForToken: Requesting token from URL: %s with data: %s", tokenURL, data.Encode())

	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		global.Log.Errorf("ExchangeCodeForToken: HTTP POST request failed: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	global.Log.Infof("ExchangeCodeForToken: Response Status Code: %d", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	global.Log.Infof("ExchangeCodeForToken: Response Body: %s", string(body))

	if resp.StatusCode != 200 {
		return "", errors.New("failed to get access_token: " + string(body))
	}

	// 根据水利部标准，解析URL编码格式的响应体
	parsedBody, err := url.ParseQuery(string(body))
	if err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	accessToken := parsedBody.Get("access_token")
	if accessToken == "" {
		return "", errors.New("access_token not found in response")
	}

	return accessToken, nil
}

func GetUserProfile(token string) (*models.SSOUser, error) {
	url := fmt.Sprintf("%s/profile?access_token=%s", global.Config.OAuth.BaseURL, token)
	global.Log.Infof("GetUserProfile: Requesting user profile from URL: %s", url)

	resp, err := http.Get(url)
	if err != nil {
		global.Log.Errorf("GetUserProfile: HTTP GET request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	global.Log.Infof("GetUserProfile: Response Status Code: %d", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	global.Log.Infof("GetUserProfile: Response Body: %s", string(body))

	if resp.StatusCode != 200 {
		// 尝试解析错误信息
		var errorResponse struct {
			Error string `json:"error"`
		}
		err := json.Unmarshal(body, &errorResponse)
		if err == nil && errorResponse.Error != "" {
			return nil, fmt.Errorf("get profile failed: %s", errorResponse.Error)
		}
		return nil, fmt.Errorf("get profile failed: %s", string(body))
	}

	// 解析水利部标准格式的用户信息
	var userInfo map[string]interface{}
	err = json.Unmarshal(body, &userInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to parse user profile: %v", err)
	}

	// 转换为SSOUser格式
	user := &models.SSOUser{
		ID:       getStringValue(userInfo, "SSOUser.id"),
		UserName: getStringValue(userInfo, "SSOUser.userName"),
		RealName: getStringValue(userInfo, "SSOUser.persName"),
		Phone:    getStringValue(userInfo, "SSOUser.mobilenumb"),
		OrgCode:  getStringValue(userInfo, "SSOUser.orgCode"),
		DepCode:  getStringValue(userInfo, "SSOUser.depCode"),
	}

	return user, nil
}

// 辅助函数：从map中安全获取字符串值
func getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
