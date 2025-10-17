package log_api

import (
	middleware2 "application_operation_platform/middleware"
	models2 "application_operation_platform/models"
	"application_operation_platform/service/common_service"
	"application_operation_platform/utilsTools/res"
	"fmt"

	"github.com/gin-gonic/gin"
)

func (LogApi) LogRemoveView(c *gin.Context) {
	cr := middleware2.GetBind[models2.IDListRequest](c)
	log := middleware2.GetLog(c)

	count, err := common_service.Remove(models2.LogModel{}, common_service.RemoveRequest{
		IDList:   cr.IDList,
		Debug:    true,
		Msg:      "日志",
		Log:      log,
		Unscoped: true, // 启用真删除
	})
	if err != nil {
		log.Errorf("删除用户失败:%s", err)
		res.FailWithMsg(fmt.Sprintf("删除用户失败:%s", err), c)
		return
	}
	res.OkWithMsg(fmt.Sprintf("共删除:%d条,成功:%d条", len(cr.IDList), count), c)
}
