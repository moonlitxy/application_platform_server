package redis_service

import (
	"application_operation_platform/global"
	"application_operation_platform/utilsTools/jwts"
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
)

func Logout(token string) {
	claims, err := jwts.ParseToken(token)
	if err != nil {
		return
	}
	key := fmt.Sprintf("logout:%s", token)
	// 1. 如果是秒级时间戳：
	expiresAt := time.Unix(claims.ExpiresAt, 0)
	sub := expiresAt.Sub(time.Now())

	_, err = global.Redis.Set(context.Background(), key, "", sub).Result()
	if err != nil {
		logrus.Error(err)
	}
}

func HasLogout(token string) (ok bool) {
	key := fmt.Sprintf("logout:%s", token)
	// 认为有结果就是已注销
	_, err := global.Redis.Get(context.Background(), key).Result()
	if err == nil {
		return true
	}
	return false
}
