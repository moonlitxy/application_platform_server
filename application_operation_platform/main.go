package main

import (
	"application_operation_platform/core"
	_ "application_operation_platform/docs"
	"application_operation_platform/flags"
	"application_operation_platform/global"
	"application_operation_platform/routers"
	"application_operation_platform/service/directory_service"

	"github.com/sirupsen/logrus"
)

func main() {
	initializeSystem()
	flags.Run() // 解析命令行参数
	routers.Run()
}

// 初始化OAuth2客户端路由
// initializeSystem 初始化系统所有组件
// 提取为单独函数以便于系统重载时调用
func initializeSystem() {
	global.Config = core.ReadConfig()
	core.SetDefaultLogger()
	global.Log = core.GetLogger()
	global.DB = core.GetDB()
	global.Redis = core.GetRedis()

	// 执行数据库迁移
	flags.Migrate()

	// 检查关键组件是否初始化成功
	if global.Config == nil {
		logrus.Fatal("配置初始化失败")
	}
	if global.Log == nil {
		logrus.Fatal("日志初始化失败")
	}
	if global.DB == nil {
		logrus.Fatal("数据库初始化失败")
	}
	if global.Redis == nil {
		logrus.Fatal("Redis初始化失败")
	}

	// 初始化目录数据
	if err := directory_service.DirectoryApp.InitDirectoryData(); err != nil {
		logrus.Fatalf("目录数据初始化失败: %v", err)
	}
}
