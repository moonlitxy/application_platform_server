package product_api

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"application_operation_platform/utilsTools/res"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Tags			产品管理
// @Summary		获取网站链接列表
// @Description	获取所有网站链接，用于前端跳转
// @Produce		json
// @Success	200	{object}	res.Response{data=[]models.WebsiteLink}	"成功获取网站链接列表"
// @Router		/server/website_links [get]
func (i *ProductApi) GetWebsiteLinkList(c *gin.Context) {

	var links []models.WebsiteLink
	var categoryInt int
	var err error

	// 支持 categoryInt 或 categoryName 查询
	if c.Query("categoryInt") != "" {
		categoryInt, err = strconv.Atoi(c.Query("categoryInt"))
		if err != nil {
			res.FailWithMsg("无效的请求目录类型", c)
			global.Log.Errorf("无效的请求目录类型: %v", err)
			return
		}
	}

	db := global.DB.Model(&models.WebsiteLink{}).Where("is_active = ?", true)

	if categoryInt != 0 {
		db = db.Where("category_int = ?", categoryInt)
	}
	if categoryName := c.Query("categoryName"); categoryName != "" {
		db = db.Where("category_name = ?", categoryName)
	}

	db.Order("sort_order ASC").Find(&links)
	//global.Log.Infof("GetWebsiteLinkList: %v", links)
	res.OkWithData(links, c)
}
