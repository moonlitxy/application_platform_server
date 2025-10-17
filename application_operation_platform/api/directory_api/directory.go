package directory_api

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"application_operation_platform/utilsTools/res"

	"github.com/gin-gonic/gin"
)

// GetDirectoryList 获取目录列表
func (directoryApi *DirectoryApi) GetDirectoryList(c *gin.Context) {
	var directories []models.Directory
	global.DB.Find(&directories)

	res.OkWithData(directories, c)
}