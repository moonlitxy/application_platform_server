package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Avatar      string    `json:"avatar"`
	Department  string    `json:"department"`
	Position    string    `json:"position"`
	Phone       string    `json:"phone"`
	Status      string    `json:"status"` // active, inactive, suspended
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Client 客户端模型
type Client struct {
	ID          string `json:"client_id"`
	Secret      string `json:"client_secret"`
	Name        string `json:"name"`
	RedirectURI string `json:"redirect_uri"`
	Scope       string `json:"scope"`
	Status      string `json:"status"` // active, inactive
}

// AuthCode 授权码模型
type AuthCode struct {
	Code        string    `json:"code"`
	ClientID    string    `json:"client_id"`
	UserID      string    `json:"user_id"`
	RedirectURI string    `json:"redirect_uri"`
	Scope       string    `json:"scope"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// AccessToken 访问令牌模型
type AccessToken struct {
	Token     string    `json:"access_token"`
	Type      string    `json:"token_type"`
	ExpiresIn int       `json:"expires_in"`
	Scope     string    `json:"scope"`
	UserID    string    `json:"user_id"`
	ClientID  string    `json:"client_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenResponse 令牌响应
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
	Department  string `json:"department"`
	Position    string `json:"position"`
	Phone       string `json:"phone"`
}
