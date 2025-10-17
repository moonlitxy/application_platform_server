package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"oauth_server/config"
	"oauth_server/data"
	"oauth_server/models"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AuthService struct {
	authCodes    map[string]*models.AuthCode
	accessTokens map[string]*models.AccessToken
}

func NewAuthService() *AuthService {
	return &AuthService{
		authCodes:    make(map[string]*models.AuthCode),
		accessTokens: make(map[string]*models.AccessToken),
	}
}

// GenerateAuthCode 生成授权码
func (s *AuthService) GenerateAuthCode(clientID, userID, redirectURI, scope string) (string, error) {
	// 验证客户端
	client := data.GetClientByID(clientID)
	if client == nil {
		return "", fmt.Errorf("invalid client_id")
	}

	// 验证用户
	user := data.GetUserByID(userID)
	if user == nil {
		return "", fmt.Errorf("invalid user_id")
	}

	// 生成随机授权码
	codeBytes := make([]byte, 32)
	if _, err := rand.Read(codeBytes); err != nil {
		return "", fmt.Errorf("failed to generate auth code: %v", err)
	}
	code := hex.EncodeToString(codeBytes)

	// 存储授权码
	authCode := &models.AuthCode{
		Code:        code,
		ClientID:    clientID,
		UserID:      userID,
		RedirectURI: redirectURI,
		Scope:       scope,
		ExpiresAt:   time.Now().Add(time.Duration(config.AppConfig.OAuth.AuthCodeExpires) * time.Second),
		CreatedAt:   time.Now(),
	}

	s.authCodes[code] = authCode

	logrus.Infof("生成授权码: %s, 用户: %s, 客户端: %s", code, userID, clientID)
	return code, nil
}

// ExchangeCodeForToken 用授权码交换访问令牌
func (s *AuthService) ExchangeCodeForToken(code, clientID, clientSecret, redirectURI string) (*models.TokenResponse, error) {
	// 验证客户端
	client := data.ValidateClient(clientID, clientSecret, redirectURI)
	if client == nil {
		return nil, fmt.Errorf("invalid client credentials or redirect_uri")
	}

	// 查找授权码
	authCode, exists := s.authCodes[code]
	if !exists {
		return nil, fmt.Errorf("invalid authorization code")
	}

	// 检查授权码是否过期
	if time.Now().After(authCode.ExpiresAt) {
		delete(s.authCodes, code)
		return nil, fmt.Errorf("authorization code expired")
	}

	// 检查客户端ID是否匹配
	if authCode.ClientID != clientID {
		return nil, fmt.Errorf("client_id mismatch")
	}

	// 检查重定向URI是否匹配
	if authCode.RedirectURI != redirectURI {
		return nil, fmt.Errorf("redirect_uri mismatch")
	}

	// 删除已使用的授权码
	delete(s.authCodes, code)

	// 生成访问令牌
	accessToken, err := s.generateAccessToken(authCode.UserID, clientID, authCode.Scope)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %v", err)
	}

	logrus.Infof("授权码交换成功: 用户 %s, 客户端 %s", authCode.UserID, clientID)

	return &models.TokenResponse{
		AccessToken: accessToken.Token,
		TokenType:   accessToken.Type,
		ExpiresIn:   accessToken.ExpiresIn,
		Scope:       accessToken.Scope,
	}, nil
}

// generateAccessToken 生成访问令牌
func (s *AuthService) generateAccessToken(userID, clientID, scope string) (*models.AccessToken, error) {
	// 生成JWT令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   userID,
		"client_id": clientID,
		"scope":     scope,
		"exp":       time.Now().Add(time.Duration(config.AppConfig.OAuth.TokenExpires) * time.Second).Unix(),
		"iat":       time.Now().Unix(),
		"jti":       uuid.New().String(),
	})

	tokenString, err := token.SignedString([]byte(config.AppConfig.JWT.Secret))
	if err != nil {
		return nil, err
	}

	accessToken := &models.AccessToken{
		Token:     tokenString,
		Type:      "Bearer",
		ExpiresIn: config.AppConfig.OAuth.TokenExpires,
		Scope:     scope,
		UserID:    userID,
		ClientID:  clientID,
		ExpiresAt: time.Now().Add(time.Duration(config.AppConfig.OAuth.TokenExpires) * time.Second),
		CreatedAt: time.Now(),
	}

	s.accessTokens[tokenString] = accessToken

	return accessToken, nil
}

// ValidateAccessToken 验证访问令牌
func (s *AuthService) ValidateAccessToken(tokenString string) (*models.AccessToken, error) {
	// 检查内存中的令牌
	if token, exists := s.accessTokens[tokenString]; exists {
		if time.Now().After(token.ExpiresAt) {
			delete(s.accessTokens, tokenString)
			return nil, fmt.Errorf("access token expired")
		}
		return token, nil
	}

	// 尝试解析JWT令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.AppConfig.JWT.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// 检查过期时间
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				return nil, fmt.Errorf("token expired")
			}
		}

		userID, _ := claims["user_id"].(string)
		clientID, _ := claims["client_id"].(string)
		scope, _ := claims["scope"].(string)

		return &models.AccessToken{
			Token:     tokenString,
			Type:      "Bearer",
			UserID:    userID,
			ClientID:  clientID,
			Scope:     scope,
			ExpiresAt: time.Unix(int64(claims["exp"].(float64)), 0),
		}, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// GetUserInfo 获取用户信息
func (s *AuthService) GetUserInfo(tokenString string) (map[string]interface{}, error) {
	accessToken, err := s.ValidateAccessToken(tokenString)
	if err != nil {
		return nil, err
	}

	user := data.GetUserByID(accessToken.UserID)
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	// 根据水利部标准返回用户信息
	userInfo := map[string]interface{}{
		"authWay":              "8",
		"credentialType":       "CimsCredential",
		"department":           user.Department,
		"employeenum":          user.ID,
		"permissions":          "",
		"phone":                user.Phone,
		"realname":             user.DisplayName,
		"roles":                "",
		"signs":                "",
		"SSOUser.depCode":      user.Department,
		"SSOUser.depName":      user.Department,
		"SSOUser.id":           user.ID,
		"SSOUser.isValidUser":  "3",
		"SSOUser.jurdAreaType": "1",
		"SSOUser.mobilenumb":   user.Phone,
		"SSOUser.modifier":     user.ID,
		"SSOUser.orgCode":      "1110000000001332XW",
		"SSOUser.orgJurd":      "000000000000",
		"SSOUser.orgName":      user.Department,
		"SSOUser.persCode":     user.ID,
		"SSOUser.persId":       user.ID,
		"SSOUser.persName":     user.DisplayName,
		"SSOUser.roleLength":   "1",
		"SSOUser.status":       "1",
		"SSOUser.ts":           time.Now().Format("2006-01-02T15:04:05+08:00"),
		"SSOUser.userName":     user.Username,
		"SSOUser.userPassword": "461E2ABBA175934AD4766BF71856B233",
		"userid":               user.ID,
		"username":             user.Username,
		"id":                   user.Phone,
	}

	return userInfo, nil
}

// CleanupExpiredTokens 清理过期的令牌
func (s *AuthService) CleanupExpiredTokens() {
	now := time.Now()

	// 清理过期的授权码
	for code, authCode := range s.authCodes {
		if now.After(authCode.ExpiresAt) {
			delete(s.authCodes, code)
		}
	}

	// 清理过期的访问令牌
	for token, accessToken := range s.accessTokens {
		if now.After(accessToken.ExpiresAt) {
			delete(s.accessTokens, token)
		}
	}
}
