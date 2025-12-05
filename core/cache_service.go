package core

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const recordCacheNamespace = "pb:cache"

// RecordCacheService wraps the configured cache backend used for caching collection reads.
type RecordCacheService struct {
	client  *redis.Client
	enabled bool
}

// NewRecordCacheService initializes a new RecordCacheService based on the provided settings.
func NewRecordCacheService(cfg CacheConfig) (*RecordCacheService, error) {
	service := &RecordCacheService{
		enabled: cfg.Enabled,
	}

	if !cfg.Enabled {
		return service, nil
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	opts := &redis.Options{
		Addr:     addr,
		Username: cfg.Username,
		Password: cfg.Password,
		DB:       cfg.Database,
	}

	if cfg.UseTLS {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, err
	}

	service.client = client

	return service, nil
}

// Enabled reports whether the cache service is ready to be used.
func (s *RecordCacheService) Enabled() bool {
	return s != nil && s.enabled && s.client != nil
}

// Close terminates the underlying cache client connection.
func (s *RecordCacheService) Close() error {
	if s == nil || s.client == nil {
		return nil
	}

	return s.client.Close()
}

// Fetch returns the cached payload for the provided key (if any).
func (s *RecordCacheService) Fetch(ctx context.Context, key string) ([]byte, error) {
	if !s.Enabled() || key == "" {
		return nil, nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	res, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}

	return res, err
}

// Store saves the provided payload in the cache for the specified TTL.
func (s *RecordCacheService) Store(ctx context.Context, key string, payload []byte, ttl time.Duration) error {
	if !s.Enabled() || key == "" || len(payload) == 0 || ttl <= 0 {
		return nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	return s.client.Set(ctx, key, payload, ttl).Err()
}

// InvalidateCollection removes all cached entries for the specified collection.
func (s *RecordCacheService) InvalidateCollection(ctx context.Context, collectionId string) error {
	if !s.Enabled() || collectionId == "" {
		return nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	pattern := RecordCacheCollectionPrefix(collectionId) + "*"

	var cursor uint64
	for {
		keys, nextCursor, err := s.client.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err := s.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		if nextCursor == 0 {
			break
		}

		cursor = nextCursor
	}

	return nil
}

// RecordCacheCollectionPrefix returns the redis namespace prefix for the provided collection.
func RecordCacheCollectionPrefix(collectionId string) string {
	return fmt.Sprintf("%s:%s:", recordCacheNamespace, collectionId)
}

// BuildRecordCacheKey builds a redis key for the provided collection, scope and hashed payload.
func BuildRecordCacheKey(collectionId, scope, hash string) string {
	return fmt.Sprintf("%s%s:%s", RecordCacheCollectionPrefix(collectionId), scope, hash)
}

// InvalidateCollectionCache is a helper that invalidates all cached entries for the provided collection.
func InvalidateCollectionCache(app App, collectionId string) {
	if app == nil || collectionId == "" {
		return
	}

	service := app.CacheService()
	if service == nil || !service.Enabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := service.InvalidateCollection(ctx, collectionId); err != nil {
		app.Logger().Debug(
			"Failed to invalidate cached collection reads",
			slog.String("collectionId", collectionId),
			slog.String("error", err.Error()),
		)
	}
}
