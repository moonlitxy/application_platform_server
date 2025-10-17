package models

import (
	"gorm.io/gorm"
)

// Directory 目录表
type Directory struct {
	gorm.Model
	Name     string `gorm:"type:varchar(255);not null;comment:目录名称" json:"name"`
	ParentID uint   `gorm:"comment:父目录ID" json:"parent_id"`
	Type     string `gorm:"type:varchar(50);comment:目录类型（水网数据目录/流域数据目录）" json:"type"`
	Icon     string `gorm:"type:varchar(255);comment:目录图标" json:"icon"`
	Order    int    `gorm:"comment:排序" json:"order"`
}