package repository

import (
"context"

"github.com/go-redis/redis/v8"
"github.com/jmoiron/sqlx"
amqp "github.com/rabbitmq/amqp091-go"
)

type Repository struct {
db     *sqlx.DB
redis  *redis.Client
rabbit *amqp.Connection
}

func New(db *sqlx.DB, redisClient *redis.Client, rabbitConn *amqp.Connection) *Repository {
return &Repository{
db:     db,
redis:  redisClient,
rabbit: rabbitConn,
}
}

func (r *Repository) PingDB(ctx context.Context) error {
if r.db == nil {
return nil
}
return r.db.PingContext(ctx)
}

func (r *Repository) PingRedis(ctx context.Context) error {
if r.redis == nil {
return nil
}
return r.redis.Ping(ctx).Err()
}

func (r *Repository) PingRabbit() error {
if r.rabbit == nil || r.rabbit.IsClosed() {
return nil
}
return nil
}
