package flags

import (
	"application_operation_platform/global"
	"application_operation_platform/models"

	"github.com/sirupsen/logrus"
)

func Migrate() {
	err := global.DB.AutoMigrate(
		&models.UserModel{},
		// 统计指标表结构
		&models.ResearchReportIndicators{},
		&models.CopyrightsIndicators{},
		&models.IndustryStandardIndicators{},
		&models.ApplicationCaseIndicators{},

		// 产品展示模块表结构
		&models.ResearchReport{},
		&models.IndustryStandard{},
		&models.Patent{},
		&models.SoftwareCopyright{},
		&models.WebsiteLink{},
		&models.Directory{},
	)
	if err != nil {
		logrus.Fatalf("表结构迁移失败,%s", err)
		return
	}
	logrus.Info("表结构迁移成功")
}
