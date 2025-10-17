package core

import (
	"application_operation_platform/global"
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

var client *redis.Client

func InitRedis() *redis.Client {

	var conf = global.Config.Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     conf.Addr,
		Password: conf.Password,
		DB:       conf.DB,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		logrus.Fatalf("连接redis失败 %s", err)
		return nil
	}
	logrus.Infof("成功连接redis")
	return rdb
}

var onceRedis sync.Once

func GetRedis() *redis.Client {
	onceRedis.Do(func() {
		client = InitRedis()
	})
	return client
}
