package redis

import (
	"context"
	"log"
	"time"

	"realtime-mempool-monitor/internal/config"

	"github.com/redis/go-redis/v9"
)

type RedisProducer struct {
	client *redis.Client
	stream string
}

func NewRedisProducer(cfg *config.Config) *RedisProducer {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisURL,
	})
	return &RedisProducer{client: rdb, stream: cfg.RedisStream}
}

func (p *RedisProducer) Push(data []byte) {
	ctx := context.Background()

	_, err := p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Values: map[string]interface{}{
			"payload": data,
			"time":    time.Now().Unix(),
		},
	}).Result()

	if err != nil {
		log.Println("❌ Redis push failed:", err)
	}
}
