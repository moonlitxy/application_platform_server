package models

// 产品展示模块表结构

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ResearchReport 研究报告表结构
type ResearchReport struct {
	gorm.Model
	Title       string `gorm:"size:255;not null;comment:研究报告标题" json:"title"`
	PublishDate string `gorm:"size:10;not null;comment:发布日期" json:"publishDate"` // Format: YYYY-MM-DD
	Department  string `gorm:"size:100;not null;comment:发布部门" json:"department"`
	Content     string `gorm:"type:text;comment:研究报告内容摘要" json:"content"`
}

// TableName 指定表名
func (ResearchReport) TableName() string {
	return "research_reports"
}

// Patent 发明专利表结构
type Patent struct {
	gorm.Model
	PatentName      string `gorm:"size:255;not null;comment:专利名称" json:"patentName"`
	PatentNumber    string `gorm:"size:50;not null;unique;comment:专利号" json:"patentNumber"`
	ApplicantUnit   string `gorm:"size:100;not null;comment:申请单位" json:"applicantUnit"`
	ApplicationDate string `gorm:"size:10;not null;comment:申请日期" json:"applicationDate"` // Format: YYYY-MM-DD
}

// TableName 指定表名
func (Patent) TableName() string {
	return "patents"
}

// SoftwareCopyright 软件著作表结构
type SoftwareCopyright struct {
	gorm.Model
	SoftwareName       string `gorm:"size:255;not null;comment:软著名称" json:"softwareName"`
	RegistrationNumber string `gorm:"size:50;not null;unique;comment:软著登记号" json:"registrationNumber"`
	DevelopmentUnit    string `gorm:"size:100;not null;comment:开发单位" json:"developmentUnit"`
	RegistrationDate   string `gorm:"size:10;not null;comment:登记日期" json:"registrationDate"` // Format: YYYY-MM-DD
}

// TableName 指定表名
func (SoftwareCopyright) TableName() string {
	return "software_copyrights"
}

// IndustryStandard 行业标准表结构
type IndustryStandard struct {
	gorm.Model
	StandardName    string `gorm:"size:255;not null;comment:标准名称" json:"standardName"`
	StandardNumber  string `gorm:"size:50;not null;unique;comment:标准编号" json:"standardNumber"`
	FormulatingUnit string `gorm:"size:100;not null;comment:制定单位" json:"formulatingUnit"`
	ReleaseDate     string `gorm:"size:10;not null;comment:发布日期" json:"releaseDate"` // Format: YYYY-MM-DD
}

// TableName 指定表名
func (IndustryStandard) TableName() string {
	return "industry_standards"
}

// WebsiteLink 网站链接表结构

type WebsiteLink struct {
	gorm.Model
	Name         string         `gorm:"size:100;not null;comment:系统名称" json:"name"`
	Description  string         `gorm:"size:255;comment:系统描述" json:"description"`
	IconURL      string         `gorm:"size:255;comment:图标地址" json:"iconUrl"`
	JumpURL      string         `gorm:"size:255;not null;comment:跳转地址" json:"jumpUrl"`
	CategoryInt  int            `gorm:"default:0;comment:分类编号" json:"categoryInt"`
	CategoryName string         `gorm:"size:50;comment:分类名称" json:"categoryName"`
	SortOrder    int            `gorm:"default:0;comment:排序字段" json:"sortOrder"`
	IsActive     bool           `gorm:"default:true;comment:是否启用" json:"isActive"`
	Extend       datatypes.JSON `gorm:"type:json;comment:扩展字段" json:"-"`
}

// TableName 指定表名
func (WebsiteLink) TableName() string {
	return "website_links"
}
