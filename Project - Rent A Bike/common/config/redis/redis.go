package redis

import (
	"context"
	"fmt"
	"time"

	"rent_a_bike/common/handler/log"

	"github.com/redis/go-redis/v9"
)

type Redis struct{}

var (
	ClientsRedis *redis.Client
)

func (app Redis) Connect(host, password string, db int) {
	log.Logrus("info", "🚀 starting load connection redis")

	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr:            host,
		Password:        password,
		DB:              db,
		PoolSize:        1000,
		MinIdleConns:    100,
		ConnMaxIdleTime: 10 * time.Minute,
		ConnMaxLifetime: 30 * time.Minute,
		PoolTimeout:     5 * time.Minute,
		ReadTimeout:     2 * time.Second,
		WriteTimeout:    2 * time.Second,
		DialTimeout:     1 * time.Second,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		log.Logrus("error", fmt.Sprintf("   ❌ redis  connection failed : %v", err))
		panic(fmt.Errorf("redis connection failed: : %w", err))
	}

	ClientsRedis = client

	log.Logrus("info", "✅ finish load connection redis")
}

func (app Redis) Close() {
	log.Logrus("info", "🚀 close redis connection")

	if err := ClientsRedis.Close(); err != nil {
		log.Logrus("error", fmt.Sprintf("   ❌ failed close redis : %v", err))
		panic(fmt.Errorf("redis close connection failed: : %w", err))
	}

	log.Logrus("info", fmt.Sprintf("   🛑 redis [%s] disconnected"))

	log.Logrus("info", "✅ finish close redis connection")
}
