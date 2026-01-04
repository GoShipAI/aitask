package repository

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/xiaobei/aitask/internal/config"
)

var RDB *redis.Client

func InitRedis() error {
	cfg := config.Cfg.Redis

	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()
	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}

	return nil
}
