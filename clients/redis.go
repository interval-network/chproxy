package clients

import (
	"context"
	"fmt"
	"time"

	"github.com/contentsquare/chproxy/config"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(cfg config.RedisCacheConfig) (redis.UniversalClient, error) {
	options := &redis.UniversalOptions{
		Addrs:      cfg.Addresses,
		Username:   cfg.Username,
		Password:   cfg.Password,
		PoolSize:   cfg.PoolSize,
		MaxRetries: 7,
		// Preserve the Redis cache's timeout and retry defaults across the client upgrade.
		ReadTimeout:     3 * time.Second,
		DialerRetries:   1,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
	}

	if len(cfg.Addresses) == 1 {
		options.DB = cfg.DBIndex
	}

	// maintain backwards compatibility in case of non-presence of enable_tls
	if len(cfg.CertFile) != 0 || len(cfg.KeyFile) != 0 || cfg.EnableTLS {
		tlsConfig, err := cfg.TLS.BuildTLSConfig(nil)
		if err != nil {
			return nil, err
		}
		options.TLSConfig = tlsConfig
	}

	r := redis.NewUniversalClient(options)

	err := r.Ping(context.Background()).Err()

	if err != nil {
		return nil, fmt.Errorf("failed to reach redis: %w", err)
	}

	return r, nil
}
