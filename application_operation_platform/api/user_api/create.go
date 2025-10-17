package user_api

import (
	middleware2 "application_operation_platform/middleware"
	user_service2 "application_operation_platform/service/user_service"
	"application_operation_platform/utilsTools/res"
	"fmt"

	"github.com/gin-gonic/gin"
)

type CreateRequest struct {
	Username string `json:"username" binding:"required" label:"用户名"`
	Password string `json:"password" binding:"required" label:"密码"`
	Role     int8   `json:"role" binding:"required,ne=1" label:"角色"`
}

// @Tags			用户管理
// @Summary		创建用户
// @Description	创建新用户
// @Param			data	body	CreateRequest	true	"创建用户请求"
// @Produce		json
// @Success		200	{object}	res.Response{data=int}	"用户创建成功，返回用户ID"
// @Router			/server/create [post]
func (UserApi) CreateView(c *gin.Context) {
	cr := middleware2.GetBind[CreateRequest](c)
	log := middleware2.GetLog(c)
	us := user_service2.NewUserService(log)
	user, err := us.Create(&user_service2.UserCreateRequest{
		Username: cr.Username,
		Password: cr.Password,
		Role:     cr.Role,
	})
	if err != nil {
		log.Errorf("用户创建失败 %v", err)
		res.FailWithMsg(fmt.Sprintf("用户创建失败 %v", err), c)
		return
	}

	res.OkWithData(user.ID, c)
}
