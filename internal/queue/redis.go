package queue

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrQueueEmpty = errors.New("queue empty")

type RedisQueue struct {
	client *redis.Client
	queue  string
	dlq    string
}

func NewRedisQueue(client *redis.Client, queueName, dlqName string) *RedisQueue {
	return &RedisQueue{
		client: client,
		queue:  queueName,
		dlq:    dlqName,
	}
}

func (q *RedisQueue) Enqueue(ctx context.Context, payload string) error {
	if err := q.client.LPush(ctx, q.queue, payload).Err(); err != nil {
		return fmt.Errorf("enqueue job: %w", err)
	}
	return nil
}

func (q *RedisQueue) Dequeue(ctx context.Context, timeout time.Duration) (string, error) {
	result, err := q.client.BRPop(ctx, timeout, q.queue).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrQueueEmpty
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
		return "", fmt.Errorf("dequeue job: %w", err)
	}
	if len(result) != 2 {
		return "", ErrQueueEmpty
	}
	return result[1], nil
}

func (q *RedisQueue) EnqueueDLQ(ctx context.Context, payload string) error {
	if err := q.client.LPush(ctx, q.dlq, payload).Err(); err != nil {
		return fmt.Errorf("enqueue dead-letter job: %w", err)
	}
	return nil
}

func (q *RedisQueue) Ping(ctx context.Context) error {
	return q.client.Ping(ctx).Err()
}
