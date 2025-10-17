package common_service

import (
	"application_operation_platform/core"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RemoveRequest struct {
	Debug    bool
	Where    *gorm.DB
	IDList   []uint
	Log      *logrus.Entry
	Msg      string
	Unscoped bool
}

func Remove[T any](model T, req RemoveRequest) (count int64, err error) {
	db := core.GetDB().Where("")
	deleteDB := core.GetDB()
	if req.Debug {
		db = db.Debug()
		deleteDB = deleteDB.Debug()
	}
	if req.Unscoped {
		req.Log.Infof("启用真删除")
		deleteDB = deleteDB.Unscoped() // 真删除
	}

	if req.Where != nil {
		db = db.Where(req.Where)
	}
	db = db.Where(model)

	if len(req.IDList) > 0 {
		req.Log.Infof("删除 %s,id_list: %v", req.Msg, req.IDList)
		db = db.Where("id in ?", req.IDList)
	}
	var list []T
	db.Find(&list)
	if len(list) <= 0 {
		req.Log.Infof("没查询到")
		return
	}
	//deleteDB.Unscoped().Delete(&list)  // 物理删除
	result := deleteDB.Delete(&list)
	if result.Error != nil {
		err = result.Error
		req.Log.Errorf("删除%s 失败:%s", req.Msg, err)
		return
	}

	count = result.RowsAffected
	req.Log.Infof("删除%s成功,共删除:%d条", req.Msg, count)
	return
}
