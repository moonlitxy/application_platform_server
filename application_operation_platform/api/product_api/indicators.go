package product_api

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"application_operation_platform/utilsTools/res"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"errors"
)			



// @Tags			指标管理
// @Summary		获取统计指标数据
// @Description	获取研究报告、专利软著、行业标准、应用案例等统计指标数据
// @Produce		json
type IndicatorResponse struct {
	ResearchReport   models.ResearchReportIndicators   `json:"researchReport"`
	Copyrights       models.CopyrightsIndicators       `json:"copyrights"`
	IndustryStandard models.IndustryStandardIndicators `json:"industryStandard"`
	ApplicationCase  models.ApplicationCaseIndicators  `json:"applicationCase"`
}

// @Success	200	{object}	res.Response{data=IndicatorResponse}	"成功获取统计指标数据"
// @Router		/server/indicators [get]
func (i *ProductApi) GetIndicators(c *gin.Context) {
	var researchReport models.ResearchReportIndicators
	err := global.DB.Last(&researchReport).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		res.FailWithMsg("查询研究报告失败", c)
		return
	}

	var copyrights models.CopyrightsIndicators
	err = global.DB.Last(&copyrights).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		res.FailWithMsg("查询专利软著失败", c)
		return
	}

	var industryStandard models.IndustryStandardIndicators
	err = global.DB.Last(&industryStandard).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		res.FailWithMsg("查询行业标准失败", c)
		return
	}

	var applicationCase models.ApplicationCaseIndicators
	err = global.DB.Last(&applicationCase).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		res.FailWithMsg("查询应用案例失败", c)
		return
	}

	res.OkWithData(IndicatorResponse{
		ResearchReport:   researchReport,
		Copyrights:       copyrights,
		IndustryStandard: industryStandard,
		ApplicationCase:  applicationCase,
	}, c)
}
