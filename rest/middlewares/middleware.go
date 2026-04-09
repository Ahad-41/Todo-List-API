package middleware

import (
	"todo-list-api/config"

	"github.com/redis/go-redis/v9"
)

type Middlewares struct {
	cnf *config.Config
	rdb *redis.Client
}

func NewMiddlewares(cnf *config.Config, rdb *redis.Client) *Middlewares {
	return &Middlewares{
		cnf: cnf,
		rdb: rdb,
	}
}