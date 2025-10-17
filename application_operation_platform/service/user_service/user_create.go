package user_service

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"application_operation_platform/utilsTools/pwd"
	"fmt"
)

type UserCreateRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     int8   `json:"role"`
}

func (u *UserService) Create(req *UserCreateRequest) (user models.UserModel, err error) {
	err = global.DB.Take(&user, "username = ?", req.Username).Error
	if err == nil {
		err = fmt.Errorf("用户名已存在,%s", req.Username)
		return
	}

	hashPwd, err := pwd.GenerateFromPassword(req.Password)
	if err != nil {
		err = fmt.Errorf("密码加密失败:%s", err)
		return
	}
	user = models.UserModel{
		Username: req.Username,
		Password: hashPwd,
		Role:     req.Role,
	}
	err = global.DB.Create(&user).Error
	if err != nil {
		err = fmt.Errorf("用户创建失败:%s", err)
		return
	}
	u.log.Infof("用户创建成功,用户名:%s,角色:%d", req.Username, req.Role)
	return
}
