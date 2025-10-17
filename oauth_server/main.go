package main

import (
	"oauth_server/config"
	"oauth_server/routers"

	"github.com/sirupsen/logrus"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 设置日志
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	logrus.Info("OAuth服务器启动中...")

	// 启动服务器
	routers.StartServer()
}
