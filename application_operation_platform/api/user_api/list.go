package user_api

import (
	"application_operation_platform/middleware"
	models2 "application_operation_platform/models"
	"application_operation_platform/service/common_service"
	"application_operation_platform/utilsTools/res"

	"github.com/gin-gonic/gin"
)

type UserListRequest struct {
	models2.PageInfo
	Username string `form:"username" label:"用户名"`
}

// @Tags			用户管理
// @Summary		获取用户列表
// @Description	分页获取用户列表
// @Param			username	query	string	false	"用户名"
// @Param			page		query	int		false	"页码"
// @Param			limit		query	int		false	"每页数量"
// @Produce		json
// @Success		200	{object}	res.Response{data=[]models2.UserModel}	"成功获取用户列表"
// @Router			/server/users [get]
func (UserApi) UserListView(c *gin.Context) {
	cr := middleware.GetBind[UserListRequest](c)
	list, count, _ := common_service.QueryList(models2.UserModel{}, common_service.QueryRequest{
		Debug:    true,
		PageInfo: cr.PageInfo,
		Likes:    []string{"username"},
		Preload:  []string{"LogList"},
		Sort:     "created_at desc",
	})

	res.OkWithList(list, count, c)

}

//func (UserApi) UserListView(c *gin.Context) {
//	cr := middleware.GetBind[UserListRequest](c)
//	//list := make([]models.UserModel, 0)
//	//if cr.Limit <= 0 {
//	//	cr.Limit = 10
//	//}
//	//if cr.Page <= 0 {
//	//	cr.Page = 1
//	//}
//	//offset := cr.Limit * (cr.Page - 1)
//	//query := global.DB.Where(models.UserModel{Username: cr.Username})
//	//like := global.DB.Where("")
//	//
//	//if cr.Key != "" {
//	//	like.Where("username like ?", fmt.Sprintf("%%%s%%", cr.Key))
//	//}
//	//
//	//global.DB.Offset(offset).Limit(cr.Limit).Where(like).Where(query).Find(&list)
//	//var count int64
//	//global.DB.Model(&models.UserModel{}).Where(like).Where(query).Count(&count)
//	//res.OkWithList(list, count, c)
//
//	list, count, _ := common_service.QueryList(models.UserModel{}, common_service.Request{
//		Debug:    true,
//		PageInfo: cr.PageInfo,
//		Likes:    []string{"username"},
//	})
//
//	res.OkWithList(list, count, c)
//
//}
