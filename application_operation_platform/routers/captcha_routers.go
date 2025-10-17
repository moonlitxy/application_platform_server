package routers

import (
	"application_operation_platform/api"

	"github.com/gin-gonic/gin"
)

func CaptchaRouters(r *gin.RouterGroup) {
	var app = api.APP.CaptchaApi
	r.GET("/captcha", app.GenerateView)
}
