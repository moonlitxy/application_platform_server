package product_api

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"application_operation_platform/utilsTools/res"

	"github.com/gin-gonic/gin"
)

// @Tags			产品管理
// @Summary		获取行业标准列表
// @Description	获取行业标准列表，支持分页和按标题查询
// @Produce		json
// @Param		page		query	int		true	"页码"
// @Param		pageSize	query	int		true	"每页大小"
// @Param		title		query	string	false	"标题"
// @Success	200	{object}	res.Response{data=res.PageResult{list=[]models.IndustryStandard}}	"成功获取行业标准列表"
// @Router		/server/industry-standard [get]
func (i *ProductApi) GetIndustryStandardList(c *gin.Context) {
	var req IndustryStandardListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		res.FailWithError(err, c)
		return
	}

	// 设置默认分页参数
	// 如果 page 参数不存在或为空，则设置为默认值 1
	if req.Page == 0 {
		req.Page = 1
	}
	// 如果 pageSize 参数不存在或为空，则设置为默认值 10
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	limit := req.PageSize
	offset := (req.Page - 1) * limit

	var industryStandards []models.IndustryStandard
	var total int64

	db := global.DB.Model(&models.IndustryStandard{})

	if req.StandardName != "" {
		db = db.Where("standard_name LIKE ?", "%"+req.StandardName+"%")
	}

	db.Count(&total)
	db.Limit(limit).Offset(offset).Find(&industryStandards)

	res.OkWithData(res.PageResult{
		List:  industryStandards,
		Total: total,
		Page:  req.Page,
		PageSize: req.PageSize,
	}, c)
}
