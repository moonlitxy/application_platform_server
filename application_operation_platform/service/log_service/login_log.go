package log_service

import (
	"application_operation_platform/global"
	"application_operation_platform/models"

	"github.com/gin-gonic/gin"
)

type LoginLogService struct {
	IP   string
	Addr string
}

func NewLoginLog(c *gin.Context) *LoginLogService {
	return &LoginLogService{
		IP: c.ClientIP(),
		// Addr: core.GetIpAddr(c.ClientIP()),
		Addr: c.ClientIP(),
	}
}

func (l *LoginLogService) SuccessCreateLog(userID uint, username string) {
	l.save(userID, username, "", "登录成功", true)
}

func (l *LoginLogService) FailCreateLog(username, password, title string) {

	l.save(0, username, password, "登录失败", false)
}

func (l *LoginLogService) save(userID uint, username string, password string, title string, loginStatus bool) {
	global.DB.Create(&models.LogModel{
		UserID:      userID,
		IP:          l.IP,
		Addr:        l.Addr,
		Username:    username,
		Pwd:         password,
		LoginStatus: loginStatus,
		Title:       title,
		Level:       1,
		Content:     title,
	})
}
