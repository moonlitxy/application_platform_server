package data

import (
	"oauth_server/models"
	"time"
)

// GetMockResearchReports 获取模拟研究报告数据
func GetMockResearchReports() []models.ResearchReport {
	return []models.ResearchReport{
		{
			ID:          1,
			Title:       "数字孪生流域背景下水利知识平台架构设计与开发研究",
			Author:      "水利部信息中心",
			Institution: "水利部信息中心",
			PublishDate: time.Date(2025, 8, 10, 0, 0, 0, 0, time.UTC),
			Summary:     "该研究立足数字孪生流域建设的政策背景，聚焦水利知识平台的架构设计与开发实践。首先分析数字孪生流域对知识平台的需求，包括数据整合、模型集成、可视化展示、可视化交互等；然后基于需求分析，提出知识平台的整体架构设计...",
			FileURL:     "/files/research/report_001.pdf",
			Status:      1,
			CreatedAt:   time.Now().AddDate(0, -2, -10),
			UpdatedAt:   time.Now().AddDate(0, -1, -5),
		},
		{
			ID:          2,
			Title:       "基于大数据的水资源管理决策支持系统研究",
			Author:      "水利部信息中心",
			Institution: "水利部信息中心",
			PublishDate: time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC),
			Summary:     "本研究针对水资源管理中的决策支持需求，构建基于大数据技术的智能决策支持系统。通过整合多源异构数据，建立水资源评价模型，为水资源配置和调度提供科学依据...",
			FileURL:     "/files/research/report_002.pdf",
			Status:      1,
			CreatedAt:   time.Now().AddDate(0, -3, -15),
			UpdatedAt:   time.Now().AddDate(0, -2, -8),
		},
		{
			ID:          3,
			Title:       "智慧水利物联网感知体系构建与应用研究",
			Author:      "水利部信息中心",
			Institution: "水利部信息中心",
			PublishDate: time.Date(2025, 6, 20, 0, 0, 0, 0, time.UTC),
			Summary:     "研究智慧水利物联网感知体系的构建方法和应用模式，包括传感器网络部署、数据采集传输、边缘计算处理等关键技术，为水利现代化提供技术支撑...",
			FileURL:     "/files/research/report_003.pdf",
			Status:      1,
			CreatedAt:   time.Now().AddDate(0, -4, -20),
			UpdatedAt:   time.Now().AddDate(0, -3, -12),
		},
	}
}

// GetMockPatents 获取模拟发明专利数据
func GetMockPatents() []models.Patent {
	return []models.Patent{
		{
			ID:              1,
			Title:           "水利知识平台中数字孪生学生流域型的快速构建与动态更新专利技术",
			PatentNumber:    "CN12025XXXXX",
			Applicant:       "水利部信息中心",
			ApplicationDate: time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC),
			Status:          "已授权",
			Description:     "本发明涉及一种水利知识平台中数字孪生学生流域型的快速构建与动态更新方法，通过多源数据融合和实时更新机制，实现流域数字孪生模型的高效构建和动态维护...",
			CreatedAt:       time.Now().AddDate(0, -1, -20),
			UpdatedAt:       time.Now().AddDate(0, -1, -10),
		},
		{
			ID:              2,
			Title:           "基于人工智能的水资源优化配置方法及系统",
			PatentNumber:    "CN12025XXXXY",
			Applicant:       "水利部信息中心",
			ApplicationDate: time.Date(2025, 8, 15, 0, 0, 0, 0, time.UTC),
			Status:          "申请中",
			Description:     "本发明提供一种基于人工智能的水资源优化配置方法及系统，通过机器学习算法分析历史数据和实时监测数据，实现水资源的智能化配置和调度...",
			CreatedAt:       time.Now().AddDate(0, -2, -15),
			UpdatedAt:       time.Now().AddDate(0, -1, -25),
		},
		{
			ID:              3,
			Title:           "多维度水利数据可视化展示系统",
			PatentNumber:    "CN12025XXXXZ",
			Applicant:       "水利部信息中心",
			ApplicationDate: time.Date(2025, 7, 20, 0, 0, 0, 0, time.UTC),
			Status:          "已授权",
			Description:     "本发明涉及一种多维度水利数据可视化展示系统，支持二维地图、三维场景、时间序列等多种展示方式，为水利管理决策提供直观的数据支持...",
			CreatedAt:       time.Now().AddDate(0, -3, -10),
			UpdatedAt:       time.Now().AddDate(0, -2, -5),
		},
	}
}

// GetMockSoftwareCopyrights 获取模拟软件著作权数据
func GetMockSoftwareCopyrights() []models.SoftwareCopyright {
	return []models.SoftwareCopyright{
		{
			ID:                 1,
			SoftwareName:       "水利多源知识融合系统与管理联系系统 V1.0",
			RegistrationNumber: "软著登字 2025XXXXX",
			CopyrightOwner:     "水利部信息中心",
			Developer:          "水利部信息中心",
			RegistrationDate:   time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC),
			Version:            "V1.0",
			CreatedAt:          time.Now().AddDate(0, -1, -15),
			UpdatedAt:          time.Now().AddDate(0, -1, -5),
		},
		{
			ID:                 2,
			SoftwareName:       "智慧水利综合管理平台 V2.0",
			RegistrationNumber: "软著登字 2025XXXXY",
			CopyrightOwner:     "水利部信息中心",
			Developer:          "水利部信息中心",
			RegistrationDate:   time.Date(2025, 8, 20, 0, 0, 0, 0, time.UTC),
			Version:            "V2.0",
			CreatedAt:          time.Now().AddDate(0, -2, -10),
			UpdatedAt:          time.Now().AddDate(0, -1, -20),
		},
		{
			ID:                 3,
			SoftwareName:       "水资源监测数据分析系统 V1.5",
			RegistrationNumber: "软著登字 2025XXXXZ",
			CopyrightOwner:     "水利部信息中心",
			Developer:          "水利部信息中心",
			RegistrationDate:   time.Date(2025, 7, 30, 0, 0, 0, 0, time.UTC),
			Version:            "V1.5",
			CreatedAt:          time.Now().AddDate(0, -3, -5),
			UpdatedAt:          time.Now().AddDate(0, -2, -15),
		},
	}
}

// GetMockIndustryStandards 获取模拟行业标准数据
func GetMockIndustryStandards() []models.IndustryStandard {
	return []models.IndustryStandard{
		{
			ID:             1,
			StandardName:   "数字孪生水利知识平台架构设计标准",
			StandardNumber: "SL/T XXX-2025",
			Organization:   "水利部信息中心",
			PublishDate:    time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC),
			Status:         "现行",
			Description:    "本标准规定了数字孪生水利知识平台的架构设计原则、技术要求、接口规范等内容，为水利知识平台建设提供技术指导...",
			CreatedAt:      time.Now().AddDate(0, -1, -10),
			UpdatedAt:      time.Now().AddDate(0, -1, -5),
		},
		{
			ID:             2,
			StandardName:   "水利大数据治理技术规范",
			StandardNumber: "SL/T XXY-2025",
			Organization:   "水利部信息中心",
			PublishDate:    time.Date(2025, 8, 15, 0, 0, 0, 0, time.UTC),
			Status:         "现行",
			Description:    "本规范定义了水利大数据治理的基本要求、数据质量标准、治理流程等，为水利数据资源的有效管理和利用提供指导...",
			CreatedAt:      time.Now().AddDate(0, -2, -15),
			UpdatedAt:      time.Now().AddDate(0, -1, -25),
		},
		{
			ID:             3,
			StandardName:   "智慧水利物联网设备接入标准",
			StandardNumber: "SL/T XXZ-2025",
			Organization:   "水利部信息中心",
			PublishDate:    time.Date(2025, 7, 20, 0, 0, 0, 0, time.UTC),
			Status:         "现行",
			Description:    "本标准规定了智慧水利物联网设备的接入协议、数据格式、安全要求等，确保不同厂商设备的互联互通...",
			CreatedAt:      time.Now().AddDate(0, -3, -10),
			UpdatedAt:      time.Now().AddDate(0, -2, -5),
		},
	}
}

// GetMockWebsiteLinks 获取模拟网站链接数据
func GetMockWebsiteLinks() []models.WebsiteLink {
	return []models.WebsiteLink{
		{
			ID:          1,
			Title:       "中华人民共和国水利部官网",
			URL:         "http://www.mwr.gov.cn",
			Category:    "政府网站",
			Description: "水利部官方网站，提供水利政策法规、新闻动态、办事服务等信息",
			Status:      1,
			ClickCount:  1250,
			CreatedAt:   time.Now().AddDate(0, -6, 0),
			UpdatedAt:   time.Now().AddDate(0, -1, -10),
		},
		{
			ID:          2,
			Title:       "全国水利信息网",
			URL:         "http://www.hydroinfo.gov.cn",
			Category:    "信息门户",
			Description: "全国水利信息综合门户，汇集各地水利信息资源",
			Status:      1,
			ClickCount:  890,
			CreatedAt:   time.Now().AddDate(0, -5, -15),
			UpdatedAt:   time.Now().AddDate(0, -2, -5),
		},
		{
			ID:          3,
			Title:       "水利科技网",
			URL:         "http://www.watertech.cn",
			Category:    "科技资源",
			Description: "水利科技信息平台，提供水利科研成果、技术标准等资源",
			Status:      1,
			ClickCount:  567,
			CreatedAt:   time.Now().AddDate(0, -4, -20),
			UpdatedAt:   time.Now().AddDate(0, -1, -15),
		},
		{
			ID:          4,
			Title:       "国家水利数据中心",
			URL:         "http://data.mwr.gov.cn",
			Category:    "数据服务",
			Description: "国家水利数据中心，提供水利数据查询、下载等服务",
			Status:      1,
			ClickCount:  1120,
			CreatedAt:   time.Now().AddDate(0, -3, -10),
			UpdatedAt:   time.Now().AddDate(0, -1, -8),
		},
		{
			ID:          5,
			Title:       "水利教育培训网",
			URL:         "http://edu.mwr.gov.cn",
			Category:    "教育培训",
			Description: "水利行业教育培训平台，提供在线课程、培训资源等",
			Status:      1,
			ClickCount:  445,
			CreatedAt:   time.Now().AddDate(0, -2, -25),
			UpdatedAt:   time.Now().AddDate(0, -1, -12),
		},
	}
}

// GetIndicators 获取统计指标数据
func GetIndicators() models.Indicators {
	return models.Indicators{
		ResearchReports:    len(GetMockResearchReports()),
		Patents:           len(GetMockPatents()),
		SoftwareCopyrights: len(GetMockSoftwareCopyrights()),
		IndustryStandards:  len(GetMockIndustryStandards()),
		WebsiteLinks:      len(GetMockWebsiteLinks()),
	}
}