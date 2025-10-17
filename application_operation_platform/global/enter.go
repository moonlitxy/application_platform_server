package global

import (
	"application_operation_platform/config"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var (
	Version   = "v1.0.1"
	Commit    = "v"
	BUildTime = "2025-09-03 00:00:00"
)

var (
	DB     *gorm.DB
	Config *config.Config
	Log    *logrus.Entry
	Redis  *redis.Client
	Jwt    *config.JWT
)
