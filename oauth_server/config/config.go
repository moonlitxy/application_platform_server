package config

import (
	"os"
	"strconv"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	JWT      JWT      `yaml:"jwt"`
	OAuth    OAuth    `yaml:"oauth"`
}

type Server struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
}

type Database struct {
	Type string `yaml:"type"`
	Path string `yaml:"path"`
}

type JWT struct {
	Secret  string `yaml:"secret"`
	Expires int    `yaml:"expires"` // 秒
}

type OAuth struct {
	AuthCodeExpires int `yaml:"auth_code_expires"` // 授权码过期时间（秒）
	TokenExpires    int `yaml:"token_expires"`     // 访问令牌过期时间（秒）
}

var AppConfig *Config

func InitConfig() {
	// 默认配置
	AppConfig = &Config{
		Server: Server{
			Port: getEnv("OAUTH_PORT", "8080"),
			Host: getEnv("OAUTH_HOST", "localhost"),
		},
		Database: Database{
			Type: "memory",
			Path: "oauth.db",
		},
		JWT: JWT{
			Secret:  getEnv("JWT_SECRET", "oauth_server_secret_key_2024"),
			Expires: getEnvInt("JWT_EXPIRES", 3600), // 1小时
		},
		OAuth: OAuth{
			AuthCodeExpires: getEnvInt("AUTH_CODE_EXPIRES", 600), // 10分钟
			TokenExpires:    getEnvInt("TOKEN_EXPIRES", 3600),    // 1小时
		},
	}

	// 尝试从配置文件加载
	if _, err := os.Stat("config.yaml"); err == nil {
		loadFromFile()
	}

	logrus.Infof("OAuth服务器配置加载完成: %s:%s", AppConfig.Server.Host, AppConfig.Server.Port)
}

func loadFromFile() {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		logrus.Warnf("读取配置文件失败: %v", err)
		return
	}

	var fileConfig Config
	if err := yaml.Unmarshal(data, &fileConfig); err != nil {
		logrus.Warnf("解析配置文件失败: %v", err)
		return
	}

	// 合并配置
	if fileConfig.Server.Port != "" {
		AppConfig.Server.Port = fileConfig.Server.Port
	}
	if fileConfig.Server.Host != "" {
		AppConfig.Server.Host = fileConfig.Server.Host
	}
	if fileConfig.JWT.Secret != "" {
		AppConfig.JWT.Secret = fileConfig.JWT.Secret
	}
	if fileConfig.JWT.Expires > 0 {
		AppConfig.JWT.Expires = fileConfig.JWT.Expires
	}
	if fileConfig.OAuth.AuthCodeExpires > 0 {
		AppConfig.OAuth.AuthCodeExpires = fileConfig.OAuth.AuthCodeExpires
	}
	if fileConfig.OAuth.TokenExpires > 0 {
		AppConfig.OAuth.TokenExpires = fileConfig.OAuth.TokenExpires
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
