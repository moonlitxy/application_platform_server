package models

type LogModel struct {
	Model
	Type        int8   `json:"type"`        // 日志类型
	IP          string `json:"ip"`          // 日志ip
	Addr        string `json:"addr"`        // 日志地址
	UserID      uint   `json:"userID"`      // 日志用户id
	Username    string `json:"username"`    // 日志用户名
	Pwd         string `json:"pwd"`         // 输入的错误密码，正确密码不进行展示
	LoginStatus bool   `json:"loginStatus"` // 登录状态
	Title       string `json:"title"`       // 日志标题
	Level       int8   `json:"level"`       // 日志等级
	Content     string `json:"content"`     // 日志内容，操作日志
	ServiceName string `json:"serviceName"` // 服务名称
}
