package models

import (
	"time"
)

// ResearchReport 研究报告模型
type ResearchReport struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	Institution string    `json:"institution"`
	PublishDate time.Time `json:"publish_date"`
	Summary     string    `json:"summary"`
	FileURL     string    `json:"file_url"`
	Status      int       `json:"status"` // 1:已发布 0:草稿
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Patent 发明专利模型
type Patent struct {
	ID              int       `json:"id"`
	Title           string    `json:"title"`
	PatentNumber    string    `json:"patent_number"`
	Applicant       string    `json:"applicant"`
	ApplicationDate time.Time `json:"application_date"`
	Status          string    `json:"status"` // 申请中、已授权、已失效
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SoftwareCopyright 软件著作权模型
type SoftwareCopyright struct {
	ID                 int       `json:"id"`
	SoftwareName       string    `json:"software_name"`
	RegistrationNumber string    `json:"registration_number"`
	CopyrightOwner     string    `json:"copyright_owner"`
	Developer          string    `json:"developer"`
	RegistrationDate   time.Time `json:"registration_date"`
	Version            string    `json:"version"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// IndustryStandard 行业标准模型
type IndustryStandard struct {
	ID             int       `json:"id"`
	StandardName   string    `json:"standard_name"`
	StandardNumber string    `json:"standard_number"`
	Organization   string    `json:"organization"`
	PublishDate    time.Time `json:"publish_date"`
	Status         string    `json:"status"` // 现行、废止、修订中
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// WebsiteLink 网站链接模型
type WebsiteLink struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Status      int       `json:"status"` // 1:有效 0:无效
	ClickCount  int       `json:"click_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Indicators 统计指标模型
type Indicators struct {
	ResearchReports   int `json:"research_reports"`
	Patents          int `json:"patents"`
	SoftwareCopyrights int `json:"software_copyrights"`
	IndustryStandards int `json:"industry_standards"`
	WebsiteLinks     int `json:"website_links"`
}

// PaginationRequest 分页请求参数
type PaginationRequest struct {
	Page   int    `json:"page" form:"page"`
	Size   int    `json:"size" form:"size"`
	Search string `json:"search" form:"search"`
}

// PaginationResponse 分页响应结构
type PaginationResponse struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// APIResponse 统一API响应结构
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}