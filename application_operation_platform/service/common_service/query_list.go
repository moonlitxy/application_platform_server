package common_service

import (
	"application_operation_platform/core"
	"application_operation_platform/models"

	"gorm.io/gorm"
)

type QueryRequest struct {
	Debug    bool
	Likes    []string
	Where    *gorm.DB
	Preload  []string
	Sort     string
	PageInfo models.PageInfo
}

func QueryList[T any](model T, req QueryRequest) (list []T, count int64, err error) {
	db := core.GetDB().Where("")
	if req.Debug {
		db = db.Debug()
	}

	// 预加载
	for _, s := range req.Preload {
		db = db.Preload(s)
	}

	// 精确匹配
	db = db.Where(model)

	// 高级查询
	if req.Where != nil {
		db = db.Where(req.Where)
	}

	// 模糊匹配
	if req.PageInfo.Key != "" {
		like := core.GetDB().Where("")
		for _, column := range req.Likes {
			// 使用参数化查询防止SQL注入
			like.Or(column+" like ?", "%"+req.PageInfo.Key+"%")
		}
		db = db.Where(like)
	}

	// 分页
	if req.PageInfo.Limit <= 0 {
		req.PageInfo.Limit = 10
	}
	if req.PageInfo.Page <= 0 {
		req.PageInfo.Page = 1
	}
	offset := req.PageInfo.Limit * (req.PageInfo.Page - 1)
	err = db.Offset(offset).Limit(req.PageInfo.Limit).Order(req.Sort).Find(&list).Error
	err = db.Count(&count).Error

	return
}
