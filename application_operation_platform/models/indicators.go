package models

import (
	"time"

	"gorm.io/gorm"
)

type basicModel struct {
	ID        uint `gorm:"primary_key"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// 研究报告 (Research Report)
type ResearchReportIndicators struct {
	// basicModel          `json:"-"`
	gorm.Model
	Quantity            uint `json:"quantity" gorm:"comment:研究报告-累计数量"`
	CitedTimes          uint `json:"citedTimes" gorm:"comment:研究报告-被引用次数"`
	CoveredSubjectAreas uint `json:"coveredSubjectAreas" gorm:"comment:研究报告-覆盖主题领域数"`
}

// 专利软著 (Patents and Software Copyrights)
type CopyrightsIndicators struct {
	// basicModel                                      `json:"-"`
	gorm.Model
	PatentSoftwareApplications                      uint `json:"patentSoftwareApplications" gorm:"comment:专利软著-申请数"`
	PatentSoftwareAuthorizations                    uint `json:"patentSoftwareAuthorizations" gorm:"comment:专利软著-授权数"`
	PatentSoftwareDomesticInternationalDistribution uint `json:"patentSoftwareDomesticInternationalDistribution" gorm:"comment:专利软著-国内国际分布"`
}

// 行业标准 (Industry Standards)
type IndustryStandardIndicators struct {
	// basicModel            `json:"-"`
	gorm.Model
	LeadQuantity          uint `json:"leadQuantity" gorm:"comment:行业标准-牵头数量"`
	ParticipationQuantity uint `json:"participationQuantity" gorm:"comment:行业标准-参与数量"`
	AdoptionRate          uint `json:"adoptionRate" gorm:"comment:行业标准-采纳率"`
}

// 应用案例 (Application Cases)
type ApplicationCaseIndicators struct {
	// basicModel            `json:"-"`
	gorm.Model
	OnlineProjectQuantity uint `json:"onlineProjectQuantity" gorm:"comment:应用案例-累计上线项目数"`
	ServiceArea           uint `json:"serviceArea" gorm:"comment:应用案例-服务区域"`
	TypicalCaseHighlights uint `json:"typicalCaseHighlights" gorm:"comment:应用案例-典型案例亮点"`
}
