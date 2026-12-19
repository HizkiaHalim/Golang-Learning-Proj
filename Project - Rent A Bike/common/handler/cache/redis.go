package cache

import (
	"context"
	"time"

	"rent_a_bike/common/config/redis"
	"rent_a_bike/common/dto"
	"rent_a_bike/common/handler/log"
)

type CacheRedis struct{}

func (app CacheRedis) Get(key string) (string, error) {
	client := redis.ClientsRedis
	val, err := client.Get(context.TODO(), key).Result()
	if err != nil || len(val) == 0 {
		log.Logrus("error", err.Error())
		return "", err
	}
	return val, nil
}

func (app CacheRedis) Store(request dto.StoreCache) (bool, error) {
	client := redis.ClientsRedis

	var expDuration time.Duration

	switch request.TypeExp {
	case "no":
		expDuration = 0
	case "hour":
		expDuration = time.Duration(request.Exp+1) * time.Hour
	case "minute":
		expDuration = time.Duration(request.Exp+1) * time.Minute
	case "second":
		expDuration = time.Duration(request.Exp+1) * time.Second
	default:
		expDuration = 0
	}

	err := client.Set(context.TODO(), request.Key, request.Value, expDuration).Err()
	if err != nil {
		log.Logrus("error", err.Error())
		return false, err
	}
	return true, nil
}

func (app CacheRedis) Delete(key string) (bool, error) {
	client := redis.ClientsRedis

	err := client.Del(context.TODO(), key).Err()
	if err != nil {
		log.Logrus("error", err.Error())
		return false, err
	}
	return true, nil
}
