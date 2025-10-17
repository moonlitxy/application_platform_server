package core

import (
	"application_operation_platform/global"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() (database *gorm.DB) {
	var db = global.Config.DB

	var dialector gorm.Dialector
	switch strings.ToLower(db.Mode) {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			db.User,
			db.Password,
			db.Host,
			db.Port,
			db.DbName,
		)
		dialector = mysql.Open(dsn)
	case "pgsql":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
			db.Host,
			db.User,
			db.Password,
			db.DbName,
			db.Port,
		)
		dialector = postgres.Open(dsn)
	case "sqlite":
		dialector = sqlite.Open(db.Host)
	case "":
		logrus.Warnf("未配置数据库连接")
		return nil
	default:
		logrus.Fatalf("不支持的数据库mode配置")
	}
	database, err := gorm.Open(dialector, &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true, // 不生成实体外键
	})
	if err != nil {
		logrus.Fatalf("数据库连接失败 %s", err)
		return
	}
	// 配置连接池
	sqlDB, err := database.DB()
	if err != nil {
		logrus.Fatalf("获取数据库连接失败 %s", err)
		return
	}
	err = sqlDB.Ping()
	if err != nil {
		logrus.Fatalf("数据库连接失败 %s", err)
		return
	}
	// 设置连接池
	if db.MaxIdleConns == 0 {
		db.MaxIdleConns = 10
	}
	if db.MaxOpenConns == 0 {
		db.MaxOpenConns = 100
	}
	if db.ConnMaxLifetime == 0 {
		db.ConnMaxLifetime = 10000
	}

	sqlDB.SetMaxIdleConns(db.MaxIdleConns)                                    // 最大空闲连接数
	sqlDB.SetMaxOpenConns(db.MaxOpenConns)                                    // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(db.ConnMaxLifetime) * time.Second) // 连接最大生命周期
	logrus.Infof("数据库连接成功 %s", db.Mode)
	return
}

var dbClient *gorm.DB
var onceDB sync.Once

func GetDB() *gorm.DB {
	onceDB.Do(func() {
		dbClient = InitDB()
	})
	return dbClient
}
