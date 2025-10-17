package user_api

import (
	"application_operation_platform/global"
	"application_operation_platform/service/oauth_service"
	"application_operation_platform/utilsTools/jwts"
	"application_operation_platform/utilsTools/res"
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// oauth登录
func (u *UserApi) StartLogin(c *gin.Context) {
	// 生成随机的state
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)

	// 将state存储到Redis，设置5分钟过期
	err := global.Redis.Set(c, "oauth_state:"+state, "true", 5*time.Minute).Err()
	if err != nil {
		global.Log.Errorf("存储state到Redis失败: %v", err)
		res.FailWithMsg("系统错误，请稍后再试", c)
		return
	}

	url := oauth_service.GetAuthorizationURL(state)
	c.Redirect(http.StatusFound, url)
}

func (u *UserApi) OAuthCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" {
		res.FailWithMsg("未获取到授权码", c)
		return
	}

	// 验证state
	if state == "" {
		res.FailWithMsg("state参数缺失", c)
		return
	}

	// 从Redis中获取并删除state
	redisState, err := global.Redis.Get(c, "oauth_state:"+state).Result()
	if err != nil || redisState != "true" {
		global.Log.Errorf("state验证失败或已过期: %v", err)
		res.FailWithMsg("非法的state或state已过期", c)
		return
	}
	global.Redis.Del(context.TODO(), "oauth_state:"+state) // 使用后删除，防止重放攻击

	token, err := oauth_service.ExchangeCodeForToken(code)
	if err != nil {
		res.FailWithError(err, c)
		return
	}

	user, err := oauth_service.GetUserProfile(token)
	if err != nil {
		res.FailWithError(err, c)
		return
	}

	// 将OAuth Access Token存储到Redis，以用户ID作为key，并设置过期时间
	// 假设OAuth Access Token的有效期为1小时，这里设置为1小时
	err = global.Redis.Set(c, fmt.Sprintf("oauth_access_token:%s", user.ID), token, time.Hour).Err()
	if err != nil {
		global.Log.Errorf("存储OAuth Access Token到Redis失败: %v", err)
		res.FailWithMsg("系统错误，请稍后再试", c)
		return
	}

	// 生成JWT
	jwtToken, err := jwts.GetToken(jwts.ClaimsUserInfo{
		UserID: user.ID,
		Role:   user.ID,
	})
	if err != nil {
		global.Log.Errorf("生成JWT失败: %v", err)
		res.FailWithMsg("系统错误，请稍后再试", c)
		return
	}

	res.OkWithData(gin.H{
		"access_token": token,
		"jwt_token":    jwtToken,
		"user":         user,
	}, c)
}

type LoginRequest struct {
	Username    string `json:"username" binding:"required" label:"用户名"`
	Password    string `json:"password" binding:"required" label:"密码"`
	CaptchaID   string `json:"captchaID" binding:"required"`
	CaptchaCode string `json:"captchaCode" binding:"required"`
}

// @Tags			用户管理
// @Summary		用户登录
// @Description	用户登录接口
// @Param			data	body	LoginRequest	true	"登录请求"
// @Produce		json
// @Success		200	{object}	res.Response{data=string}	"登录成功，返回 token"
// @Router			/server/login [post]
/* func (UserApi) LoginView(c *gin.Context) {
	cr := middleware.GetBind[LoginRequest](c)

	loginLog := log_service.NewLoginLog(c)

	if cr.CaptchaID == "" || cr.CaptchaCode == "" {
		loginLog.FailCreateLog(cr.Username, cr.Password, cr.Username)
		res.FailWithMsg("请输入验证码", c)
		return
	}
	// 验证图片验证码，如果第一次输错，需要再次获取验证码
	if !captcha.CaptchaStore.Verify(cr.CaptchaID, cr.CaptchaCode, true) {
		loginLog.FailCreateLog(cr.Username, cr.Password, "验证码验证失败")
		res.FailWithMsg("验证码验证失败", c)
		return
	}

	// 验证用户名是否存在

	var user models.UserModel
	err := global.DB.Take(&user, "username = ?", cr.Username).Error
	if err != nil {
		loginLog.FailCreateLog(cr.Username, cr.Password, "用户名不存在")
		res.FailWithMsg("用户名不存在", c)
		return
	}

	if !pwd.CompareHashAndPassword(user.Password, cr.Password) {
		loginLog.FailCreateLog(cr.Username, cr.Password, "用户名或密码错误")
		res.FailWithMsg("用户名或密码错误", c)
		return
	}

	token, err := jwts.GetToken(jwts.ClaimsUserInfo{
		UserID: user.ID,
		Role:   user.Role,
	},
	)
	if err != nil {
		logrus.Errorf("生成token失败 %s", err)
		res.FailWithMsg("登录失败", c)
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05.000")
	global.DB.Model(&user).Update("last_login_date", now)

	loginLog.SuccessCreateLog(user.ID, user.Username)
	global.Log.Infof("用户 %s 登录成功", user.Username)
	res.OkWithData(token, c)
}
*/
