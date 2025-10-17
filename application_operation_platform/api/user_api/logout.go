package user_api

import (
	"application_operation_platform/global"
	"application_operation_platform/service/redis_service"
	"application_operation_platform/utilsTools/res"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (u *UserApi) Logout(c *gin.Context) {
	redirectURL := global.Config.OAuth.RedirectURL
	logoutURL := "https://id.mwr.cn/cas/logout?service=" + redirectURL
	c.Redirect(http.StatusFound, logoutURL)
}

// @Tags			用户管理
// @Summary		用户注销
// @Description	注销当前登录用户
// @Security		ApiKeyAuth
// @Produce		json
// @Success		200	{object}	res.Response	"注销成功"
// @Router			/server/logout [post]
func (UserApi) LogoutView(c *gin.Context) {
	token := c.GetHeader("token")
	userID := c.GetString("userID") // 从OAuthAuthMiddleware注入的上下文获取
	ExpiresAt := time.Now().Add(-time.Hour) // 强制失效

	redis_service.Logout(token)
	global.Log.Infof("用户%s 注销成功, token:%s, 失效时间:%s", userID, token, ExpiresAt)

	res.OkWithMsg("注销成功", c)
}
