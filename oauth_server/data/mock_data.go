package data

import (
	"oauth_server/models"
	"time"
)

// GetMockUsers 获取模拟用户数据
func GetMockUsers() []models.User {
	return []models.User{
		{
			ID:          "1001",
			Username:    "admin",
			Email:       "admin@example.com",
			DisplayName: "系统管理员",
			Avatar:      "https://via.placeholder.com/100x100?text=Admin",
			Department:  "信息技术部",
			Position:    "系统管理员",
			Phone:       "13800138001",
			Status:      "active",
			CreatedAt:   time.Now().AddDate(0, -6, 0),
			UpdatedAt:   time.Now().AddDate(0, -1, 0),
		},
		{
			ID:          "1002",
			Username:    "zhangsan",
			Email:       "zhangsan@example.com",
			DisplayName: "张三",
			Avatar:      "https://via.placeholder.com/100x100?text=ZS",
			Department:  "业务部门",
			Position:    "业务经理",
			Phone:       "13800138002",
			Status:      "active",
			CreatedAt:   time.Now().AddDate(0, -3, 0),
			UpdatedAt:   time.Now().AddDate(0, 0, -10),
		},
		{
			ID:          "1003",
			Username:    "lisi",
			Email:       "lisi@example.com",
			DisplayName: "李四",
			Avatar:      "https://via.placeholder.com/100x100?text=LS",
			Department:  "技术部门",
			Position:    "高级工程师",
			Phone:       "13800138003",
			Status:      "active",
			CreatedAt:   time.Now().AddDate(0, -2, 0),
			UpdatedAt:   time.Now().AddDate(0, 0, -5),
		},
		{
			ID:          "1004",
			Username:    "wangwu",
			Email:       "wangwu@example.com",
			DisplayName: "王五",
			Avatar:      "https://via.placeholder.com/100x100?text=WW",
			Department:  "财务部门",
			Position:    "财务专员",
			Phone:       "13800138004",
			Status:      "inactive",
			CreatedAt:   time.Now().AddDate(0, -1, 0),
			UpdatedAt:   time.Now().AddDate(0, 0, -30),
		},
		{
			ID:          "1005",
			Username:    "zhaoliu",
			Email:       "zhaoliu@example.com",
			DisplayName: "赵六",
			Avatar:      "https://via.placeholder.com/100x100?text=ZL",
			Department:  "人事部门",
			Position:    "人事主管",
			Phone:       "13800138005",
			Status:      "active",
			CreatedAt:   time.Now().AddDate(0, -4, 0),
			UpdatedAt:   time.Now().AddDate(0, 0, -2),
		},
	}
}

// GetMockClients 获取模拟客户端数据
func GetMockClients() []models.Client {
	return []models.Client{
		{
			ID:          "application_operation_platform",
			Secret:      "your_client_secret_here",
			Name:        "应用运营平台",
			RedirectURI: "http://localhost:8082/oauth/callback",
			Scope:       "read:user write:user",
			Status:      "active",
		},
		{
			ID:          "10001",
			Secret:      "33333",
			Name:        "测试应用",
			RedirectURI: "http://localhost:5173/callback",
			Scope:       "read:user",
			Status:      "active",
		},
		{
			ID:          "10002",
			Secret:      "44444",
			Name:        "移动应用",
			RedirectURI: "com.example.app://callback",
			Scope:       "read:user write:user read:profile",
			Status:      "active",
		},
		{
			ID:          "10003",
			Secret:      "55555",
			Name:        "已停用应用",
			RedirectURI: "http://disabled.example.com/callback",
			Scope:       "read:user",
			Status:      "inactive",
		},
	}
}

// GetUserByID 根据ID获取用户
func GetUserByID(userID string) *models.User {
	users := GetMockUsers()
	for _, user := range users {
		if user.ID == userID {
			return &user
		}
	}
	return nil
}

// GetUserByUsername 根据用户名获取用户
func GetUserByUsername(username string) *models.User {
	users := GetMockUsers()
	for _, user := range users {
		if user.Username == username {
			return &user
		}
	}
	return nil
}

// GetClientByID 根据ID获取客户端
func GetClientByID(clientID string) *models.Client {
	clients := GetMockClients()
	for _, client := range clients {
		if client.ID == clientID {
			return &client
		}
	}
	return nil
}

// ValidateClient 验证客户端
func ValidateClient(clientID, clientSecret, redirectURI string) *models.Client {
	client := GetClientByID(clientID)
	if client == nil {
		return nil
	}

	if client.Secret != clientSecret {
		return nil
	}

	if client.RedirectURI != redirectURI {
		return nil
	}

	if client.Status != "active" {
		return nil
	}

	return client
}
