package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// RedisCache Redis缓存
type RedisCache struct {
	client *redis.Client
	logger *logrus.Logger
}

// NewRedisCache 创建Redis缓存
func NewRedisCache(addr, password string, db int) (*RedisCache, error) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     10,
		MinIdleConns: 5,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	logger.Info("Redis connected successfully")

	return &RedisCache{
		client: client,
		logger: logger,
	}, nil
}

// Close 关闭Redis连接
func (r *RedisCache) Close() error {
	r.logger.Info("Redis connection closed")
	return r.client.Close()
}

// Set 设置缓存
func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal value failed: %w", err)
	}

	return r.client.Set(ctx, key, data, expiration).Err()
}

// Get 获取缓存
func (r *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found")
		}
		return err
	}

	return json.Unmarshal(data, dest)
}

// Delete 删除缓存
func (r *RedisCache) Delete(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, key).Result()
	return n > 0, err
}

// SetNX 设置缓存（仅当键不存在时）
func (r *RedisCache) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("marshal value failed: %w", err)
	}

	return r.client.SetNX(ctx, key, data, expiration).Result()
}

// Expire 设置过期时间
func (r *RedisCache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return r.client.Expire(ctx, key, expiration).Err()
}

// TTL 获取剩余过期时间
func (r *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return r.client.TTL(ctx, key).Result()
}

// CacheUser 缓存用户信息
func (r *RedisCache) CacheUser(ctx context.Context, userID string, user interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("user:%s", userID)
	return r.Set(ctx, key, user, ttl)
}

// GetCachedUser 获取缓存的用户信息
func (r *RedisCache) GetCachedUser(ctx context.Context, userID string, dest interface{}) error {
	key := fmt.Sprintf("user:%s", userID)
	return r.Get(ctx, key, dest)
}

// InvalidateUser 使用户缓存失效
func (r *RedisCache) InvalidateUser(ctx context.Context, userID string) error {
	key := fmt.Sprintf("user:%s", userID)
	return r.Delete(ctx, key)
}

// CacheTokenValidation 缓存Token验证结果
func (r *RedisCache) CacheTokenValidation(ctx context.Context, token string, result interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("token:validation:%s", token)
	return r.Set(ctx, key, result, ttl)
}

// GetCachedTokenValidation 获取缓存的Token验证结果
func (r *RedisCache) GetCachedTokenValidation(ctx context.Context, token string, dest interface{}) error {
	key := fmt.Sprintf("token:validation:%s", token)
	return r.Get(ctx, key, dest)
}

// BlacklistToken 将Token加入黑名单（用于登出）
func (r *RedisCache) BlacklistToken(ctx context.Context, token string, expiration time.Duration) error {
	key := fmt.Sprintf("token:blacklist:%s", token)
	return r.client.Set(ctx, key, "1", expiration).Err()
}

// IsTokenBlacklisted 检查Token是否在黑名单中
func (r *RedisCache) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	key := fmt.Sprintf("token:blacklist:%s", token)
	return r.Exists(ctx, key)
}

// CachePermission 缓存用户权限
func (r *RedisCache) CachePermission(ctx context.Context, userID, resource, action string, allowed bool, ttl time.Duration) error {
	key := fmt.Sprintf("permission:%s:%s:%s", userID, resource, action)
	return r.Set(ctx, key, allowed, ttl)
}

// GetCachedPermission 获取缓存的权限结果
func (r *RedisCache) GetCachedPermission(ctx context.Context, userID, resource, action string) (bool, error) {
	key := fmt.Sprintf("permission:%s:%s:%s", userID, resource, action)
	var allowed bool
	err := r.Get(ctx, key, &allowed)
	return allowed, err
}

// InvalidateUserPermissions 使用户权限缓存失效
func (r *RedisCache) InvalidateUserPermissions(ctx context.Context, userID string) error {
	pattern := fmt.Sprintf("permission:%s:*", userID)
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return r.Delete(ctx, keys...)
	}
	return nil
}
