package res

import (
	"application_operation_platform/utilsTools/validate"

	"github.com/gin-gonic/gin"
)

// 作为响应封装
type Response struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

func response(code int, data any, msg string, c *gin.Context) {
	c.JSON(200, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

func Ok(data any, msg string, c *gin.Context) {
	c.JSON(200, Response{
		Code: 0,
		Data: data,
		Msg:  msg,
	})
}

func OkWithMsg(msg string, c *gin.Context) {
	Ok(gin.H{}, msg, c)
}
func OkWithData(data any, c *gin.Context) {
	Ok(data, "成功", c)
}

func OkWithList(list any, count int64, c *gin.Context) {
	Ok(gin.H{"list": list, "count": count}, "成功", c)
}

func Fail(code int, msg string, c *gin.Context) {
	response(code, nil, msg, c)
}

func FailWithMsg(msg string, c *gin.Context) {
	response(1001, nil, msg, c)
}

func FailWithError(err error, c *gin.Context) {
	msg := validate.ValidateError(err)
	response(1001, nil, msg, c)
}

// PageResult 分页结果
type PageResult struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}
