package directory_service

import (
	"application_operation_platform/global"
	"application_operation_platform/models"
	"fmt"
	"gorm.io/gorm"
)

// InitDirectoryData 初始化目录数据
func (directoryService *DirectoryService) InitDirectoryData() error {
	directories := []models.Directory{
		// 水网数据目录
		{Name: "水网数据目录", ParentID: 0, Type: "水网数据目录", Icon: "", Order: 1},
		{Name: "水力学、河流及海岸动力学", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 1},
		{Name: "工程力学、岩土力学、工程结构及材料", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 2},
		{Name: "水文与水资源", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 3},
		{Name: "水利工程勘测", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 4},
		{Name: "水利规划", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 5},
		{Name: "水工建筑物", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 6},
		{Name: "水利工程施工", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 7},
		{Name: "水利管理", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 8},
		{Name: "防洪", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 9},
		{Name: "灌溉与排水", ParentID: 1, Type: "水网数据目录", Icon: "", Order: 10},

		// 水利工程施工子目录
		{Name: "施工导流", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 1},
		{Name: "土石方开挖", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 2},
		{Name: "地基处理", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 3},
		{Name: "错喷", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 4},
		{Name: "砌石", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 5},
		{Name: "混凝土施工", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 6},
		{Name: "碾压混凝土施工", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 7},
		{Name: "模版工程", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 8},
		{Name: "钢筋加工", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 9},
		{Name: "预制混凝土构件", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 10},
		{Name: "施工测量", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 11},
		{Name: "水利工程施工监测", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 12},
		{Name: "施工组织设计", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 13},
		{Name: "施工管理", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 14},
		{Name: "项目法管理", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 15},
		{Name: "项目法人责任制", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 16},
		{Name: "工程建设监理制", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 17},
		{Name: "工程建设招标投标制", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 18},
		{Name: "水利工程合同管理", ParentID: 8, Type: "水网数据目录", Icon: "", Order: 19},

		// 流域数据目录
		{Name: "流域数据目录", ParentID: 0, Type: "流域数据目录", Icon: "", Order: 2},
		{Name: "水力发电", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 1},
		{Name: "航道与港口", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 2},
		{Name: "城乡供水与排水", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 3},
		{Name: "水土保持", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 4},
		{Name: "环境水利", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 5},
		{Name: "水利经济", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 6},
		{Name: "水利科研、教育、信息出版、学术团体", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 7},
		{Name: "著名水利工程", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 8},
		{Name: "地方水利", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 9},
		{Name: "水利史", ParentID: 31, Type: "流域数据目录", Icon: "", Order: 10},

		// 水力发电子目录
		{Name: "水能规划", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 1},
		{Name: "水能经济", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 2},
		{Name: "水电站建筑物", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 3},
		{Name: "水轮机", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 4},
		{Name: "水轮发电机", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 5},
		{Name: "水轮发电机组", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 6},
		{Name: "水电站电气回路及变电设备", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 7},
		{Name: "水电站运行管理", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 8},
		{Name: "小水电", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 9},
		{Name: "抽水蓄能电站", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 10},
		{Name: "潮汐电站", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 11},
		{Name: "中国水电建设", ParentID: 32, Type: "流域数据目录", Icon: "", Order: 12},
	}

	for _, dir := range directories {
		var existingDir models.Directory
		// 检查是否已存在同名同父级的目录，避免重复插入
		result := global.DB.Where("name = ? AND parent_id = ?", dir.Name, dir.ParentID).First(&existingDir)
		if result.Error != nil {
			if result.Error == gorm.ErrRecordNotFound {
				// 记录不存在，可以插入
				if err := global.DB.Create(&dir).Error; err != nil {
					return fmt.Errorf("创建目录 %s 失败: %w", dir.Name, err)
				}
			} else {
				// 其他查询错误
				return fmt.Errorf("查询目录 %s 失败: %w", dir.Name, result.Error)
			}
		}
	}
	return nil
}