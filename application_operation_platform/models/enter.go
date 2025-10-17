package models

import (
	"time"

	"gorm.io/gorm"
)

type Model struct {
	ID        uint           `gorm:"primary_key" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

type PageInfo struct {
	Page  int    `form:"page"`
	Limit int    `form:"limit"`
	Key   string `form:"key"`
}

type IDListRequest struct {
	IDList []uint `json:"idlist"`
}


type Models struct {
	UserModel    UserModel
	WebsiteLink WebsiteLink
	LogModel     LogModel
	ResearchReportIndicators   ResearchReportIndicators
	SSOUser      SSOUser
	Directory    Directory
}

