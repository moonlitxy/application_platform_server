package core

import (
	"application_operation_platform/config"
	"os"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

func ReadConfig() *config.Config {
	byteData, err := os.ReadFile("settings.yaml")
	//byteData, err := os.ReadFile(flags.Options.File)
	if err != nil {
		logrus.Fatalf("读取配置文件失败: %s", err)
		return nil
	}
	var c = new(config.Config)
	err = yaml.Unmarshal(byteData, c)
	if err != nil {
		logrus.Fatalf("解析配置文件失败 %s", err)
		return nil
	}
	return c
}
