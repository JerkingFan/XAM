package redis

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client обёртка над go-redis. Если URL пустой — клиент nil, все методы no-op.
type Client struct {
	client *redis.Client
}

// New создаёт клиент по URL (например redis://localhost:6379/0 или redis://:pass@host:6379/0).
// Если url пустой — возвращает nil, nil (Redis отключён).
func New(ctx context.Context, url string) (*Client, error) {
	if url == "" {
		return nil, nil
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	opt.DialTimeout = 5 * time.Second
	opt.ReadTimeout = 3 * time.Second
	opt.WriteTimeout = 3 * time.Second
	c := redis.NewClient(opt)
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	log.Printf("Redis connected: %s", opt.Addr)
	return &Client{client: c}, nil
}

// Close закрывает соединение. Безопасно вызывать для nil.
func (c *Client) Close() error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Close()
}

// Client возвращает низкоуровневый *redis.Client для продвинутого использования.
// Если Redis не подключён — возвращает nil.
func (c *Client) Client() *redis.Client {
	if c == nil {
		return nil
	}
	return c.client
}

// Ping проверяет соединение. Для nil-клиента возвращает nil (считаем ок).
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Ping(ctx).Err()
}
