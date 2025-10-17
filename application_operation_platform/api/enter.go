package api

import (
	"application_operation_platform/api/captcha_api"
	"application_operation_platform/api/directory_api"
	"application_operation_platform/api/log_api"
	"application_operation_platform/api/oauth_api"
	"application_operation_platform/api/product_api"
	"application_operation_platform/api/user_api"
)

type ApiGroup struct {
	CaptchaApi       captcha_api.CaptchaApi
	UserApi          user_api.UserApi
	ProductApi       product_api.ProductApi
	LogApi           log_api.LogApi
	DirectoryApi     directory_api.DirectoryApi
	OAuthApi         oauth_api.OAuthClientApi
	OAuthResourceApi oauth_api.OAuthResourceApi
	OAuthAuthApi     oauth_api.OAuthAuthApi
}

var APP = new(ApiGroup)
