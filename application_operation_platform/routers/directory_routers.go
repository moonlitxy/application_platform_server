package routers

import (
	"application_operation_platform/api"

	"github.com/gin-gonic/gin"
)

func DirectoryRouter(router *gin.RouterGroup) {
	app := api.APP.DirectoryApi
	router.GET("directory_list", app.GetDirectoryList)
}