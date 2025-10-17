package user_api

import (
	"strings"

	"github.com/gin-gonic/gin"

	"application_operation_platform/service/oauth_service"
	"application_operation_platform/utilsTools/res"
)

func (u *UserApi) GetUserInfo(c *gin.Context) {
	// 1️⃣ 从请求头中获取 Authorization
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		res.FailWithMsg("missing Authorization header", c)
		return
	}

	// 2️⃣ 规范格式是：Authorization: Bearer <token>
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		res.FailWithMsg("无效的令牌", c)
		return
	}

	token := strings.TrimPrefix(authHeader, prefix)

	// 3️⃣ 调用 OAuth 服务获取用户信息
	user, err := oauth_service.GetUserProfile(token)
	if err != nil {
		res.FailWithMsg(err.Error(), c)
		return
	}

	// 4️⃣ 返回用户信息
	res.OkWithData(user, c)
}
