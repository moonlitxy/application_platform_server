package log_api

import (
	"application_operation_platform/middleware"
	models2 "application_operation_platform/models"
	"application_operation_platform/service/common_service"
	"application_operation_platform/utilsTools/res"

	"github.com/gin-gonic/gin"
)

type LogApi struct {
}

type LogListRequest struct {
	models2.PageInfo
	LogType int8   `form:"log_type"` // 1登录日志
	IP      string `form:"ip"`
	Addr    string `form:"addr"`
}

func (LogApi) LogListView(c *gin.Context) {
	cr := middleware.GetBind[LogListRequest](c)
	list, count, _ := common_service.QueryList(models2.LogModel{
		Type: cr.LogType,
		IP:   cr.IP,
		Addr: cr.Addr},
		common_service.QueryRequest{
			PageInfo: cr.PageInfo,
			Likes:    []string{"username"},
			Sort:     "created_at desc",
		})

	res.OkWithList(list, count, c)

}
