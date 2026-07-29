package configs

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var Redis *redis.Client

func ConnectionRedis() error {
	cfg := NewConfig().Redis

	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Pass,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Redis.Ping(ctx).Err(); err != nil {
		zap.L().Error("[Redis] ConnectionRedis - ping", zap.Error(err))
		return err
	}

	zap.L().Info("[Redis] connection established successfully")

	return nil
}

func CloseRedis() {
	if Redis == nil {
		return
	}

	if err := Redis.Close(); err != nil {
		zap.L().Error("[Redis] CloseRedis", zap.Error(err))
	}
}