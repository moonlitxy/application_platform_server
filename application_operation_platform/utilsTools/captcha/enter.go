package captcha

import "github.com/mojocn/base64Captcha"

// 用来后续校验的，默认内存存储
var CaptchaStore = base64Captcha.DefaultMemStore
