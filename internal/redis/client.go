package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid" // Added UUID support
	"github.com/redis/go-redis/v9"
	"github.com/vivek863/go-rate-limiter/internal/config"
)

type RedisClient struct {
	Client *redis.Client
}

// Lua Script - Updated to use ARGV[4] for a unique member identity
const slidingWindowLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4] -- This is our unique UUID string
local clearBefore = now - window

-- 1. Remove old entries outside the window
redis.call('ZREMRANGEBYSCORE', key, 0, clearBefore)

-- 2. Check current count
local currentCount = redis.call('ZCARD', key)

if currentCount < limit then
    -- 3. Add current timestamp as SCORE, and unique UUID as MEMBER
    -- This prevents overwriting in high-speed loops
    redis.call('ZADD', key, now, member)
    redis.call('PEXPIRE', key, window)
    return 1
else
    return 0
end
`

func NewRedisClient(cfg *config.Config) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}

	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) CheckLimit(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	now := time.Now().UnixMilli()
	windowMilli := windowSeconds * 1000

	// Create a unique identifier: "timestamp:uuid"
	uniqueID := uuid.New().String()
	member := fmt.Sprintf("%d:%s", now, uniqueID)

	// Execute Lua Script - Notice we pass 'member' as the last argument
	result, err := r.Client.Eval(ctx, slidingWindowLua, []string{key}, now, windowMilli, limit, member).Result()
	if err != nil {
		return false, err
	}

	return result.(int64) == 1, nil
}
