package models

type RoleInfo struct {
	ID        string `json:"id"`
	RoleCode  string `json:"roleCode"`
	RoleName  string `json:"roleName"`
	RoleType  string `json:"roleType"`
	Status    string `json:"status"`
	OrgCode   string `json:"orgCode"`
	OrgName   string `json:"orgName"`
	SysCode   string `json:"sysCode"`
}

type SSOUser struct {
	ID             string     `json:"id"`
	PersCode       string     `json:"persCode"`
	UserName       string     `json:"userName"`
	RealName       string     `json:"realname"`
	OrgCode        string     `json:"orgCode"`
	DepCode        string     `json:"depCode"`
	Phone          string     `json:"phone"`
	UserState      string     `json:"userState"`
	CACertification string    `json:"CACertification"`
	RoleInfoList   []RoleInfo `json:"roleInfoList"`
}
