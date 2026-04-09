package redis

import (
	"context"
	"fmt"
	"todo-list-api/config"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(cnf *config.RedisConfig) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%d", cnf.Host, cnf.Port)
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	// Check connection
	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	return rdb, nil
}
