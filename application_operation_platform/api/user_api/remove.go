package user_api

import (
	middleware2 "application_operation_platform/middleware"
	models2 "application_operation_platform/models"
	"application_operation_platform/service/common_service"
	"application_operation_platform/utilsTools/res"
	"fmt"

	"github.com/gin-gonic/gin"
)

// @Tags			用户管理
// @Summary		删除用户
// @Description	根据用户ID删除用户
// @Param			data	body	models2.IDListRequest	true	"用户ID列表"
// @Produce		json
// @Success		200	{object}	res.Response	"成功删除用户"
// @Router			/server/user/remove [delete]
func (UserApi) UserRemoveView(c *gin.Context) {
	cr := middleware2.GetBind[models2.IDListRequest](c)
	log := middleware2.GetLog(c)

	count, err := common_service.Remove(models2.UserModel{}, common_service.RemoveRequest{
		IDList: cr.IDList,
		Debug:  true,
		Msg:    "用户",
		Log:    log,
	})
	if err != nil {
		log.Errorf("删除用户失败:%s", err)
		res.FailWithMsg(fmt.Sprintf("删除用户失败:%s", err), c)
		return
	}
	res.OkWithMsg(fmt.Sprintf("共删除:%d条,成功:%d条", len(cr.IDList), count), c)
}

// 初版 不使用
func (UserApi) UserRemoveViewCP(c *gin.Context) {
	cr := middleware2.GetBind[models2.IDListRequest](c)
	log := middleware2.GetLog(c)
	//var lsit []models.UserModel
	//global.DB.Find(&lsit, "id in ?", cr.IDList)
	//var count = int64(0)
	//if len(lsit) > 0 {
	//	deleteClient := global.DB.Delete(&lsit)
	//	if deleteClient.Error != nil {
	//		msg := fmt.Sprintf("删除用户失败:%s", deleteClient.Error)
	//		log.Errorf(msg)
	//		log.Errorf("idlist:%v", cr.IDList)
	//		res.FailWithMsg(msg, c)
	//		return
	//	}
	//	count = deleteClient.RowsAffected
	//}
	//msg := fmt.Sprintf("共删除:%d条,成功:%d条", len(cr.IDList), count)
	//log.Info(msg)
	//log.Infof("删除的用户信息 idlist:%v", cr.IDList)
	count, err := common_service.Remove(models2.UserModel{}, common_service.RemoveRequest{
		IDList: cr.IDList,
		Debug:  true,
		Msg:    "用户",
		Log:    log,
	})
	if err != nil {
		log.Errorf("删除用户失败:%s", err)
		res.FailWithMsg(fmt.Sprintf("删除用户失败:%s", err), c)
		return
	}
	res.OkWithMsg(fmt.Sprintf("共删除:%d条,成功:%d条", len(cr.IDList), count), c)
}
