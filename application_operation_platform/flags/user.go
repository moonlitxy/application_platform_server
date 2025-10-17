package flags

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	user_service2 "application_operation_platform/service/user_service"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"golang.org/x/term"
)

type User struct {
}

func (User) Create(value string) {
	var user user_service2.UserCreateRequest
	fmt.Println("请选择角色： 1 管理员 2 普通用户")
	_, err := fmt.Scanln(&user.Role)
	if err != nil {
		fmt.Println("输入错误", err)
		return
	}
	if user.Role != 1 && user.Role != 2 {
		fmt.Println("用户角色输入错误", err)
		return
	}
	fmt.Println("请输入用户名")
	fmt.Scanln(&user.Username)

	var u models.UserModel
	err = global.DB.Take(&u, "username = ?", user.Username).Error
	if err == nil {
		fmt.Println("用户名已存在")
		return
	}

	fmt.Println("请输入密码")
	password, err := term.ReadPassword(int(os.Stdin.Fd())) // 读取用户输入的密码
	if err != nil {
		fmt.Println("读取密码时出错:", err)
		return
	}
	fmt.Println("请再次输入密码")
	rePassword, err := term.ReadPassword(int(os.Stdin.Fd())) // 读取用户输入的密码
	if err != nil {
		fmt.Println("读取密码时出错:", err)
		return
	}
	if string(password) != string(rePassword) {
		fmt.Println("两次密码不一致")
		return
	}

	us := user_service2.NewUserService(global.Log)
	_, err = us.Create(&user)
	if err != nil {
		logrus.Fatal(err)
	}


}
func (User) List() {
	var userList []models.UserModel
	global.DB.Order("created_at desc").Limit(10).Find(&userList)
	for _, model := range userList {
		fmt.Printf("用户id：%d  用户名：%s 用户角色：%d 创建时间：%s\n",
			model.ID,
			model.Username,
			model.Role,
			model.CreatedAt.Format("2006-01-02 15:04:05"),
		)
	}
}
