package models

import "gorm.io/gorm"

type UserModel struct {
	Model
	Username      string     `gorm:"size:32" json:"username"`      // 用户名
	Role          int8       `json:"role"`                         // 角色 1 管理员 2 普通用户 3只读
	Password      string     `gorm:"size:64" json:"-"`             // 密码
	LastLoginDate string     `gorm:"size:32" json:"lastLoginDate"` // 最后登录时间
	LogList       []LogModel `gorm:"foreignKey:UserID" json:"logList"`
}

func (u *UserModel) BeforeSave(tx *gorm.DB) error {
	return nil
}
