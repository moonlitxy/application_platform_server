package product_api

// PageInfo 通用分页参数
type PageInfo struct {
	Page     int `json:"page" form:"page"`         // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// ResearchReportListRequest 查询研究报告列表请求
type ResearchReportListRequest struct {
	PageInfo
	Title string `json:"title" form:"title"` // 标题
}

// PatentListRequest 查询发明专利列表请求
type PatentListRequest struct {
	PageInfo
	Title string `json:"title" form:"title"` // 标题
}

// SoftwareCopyrightListRequest 查询软件著作列表请求
type SoftwareCopyrightListRequest struct {
	PageInfo
	Title string `json:"title" form:"title"` // 标题
}

// IndustryStandardListRequest 查询行业标准列表请求
type IndustryStandardListRequest struct {
	PageInfo
	StandardName string `json:"standardName" form:"standardName"` // 标准名称
}