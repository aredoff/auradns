package clickhouse

import (
	"context"
	"fmt"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
)

const QueryStatsTable = "query_stats"

const createQueryStatsDDL = `
CREATE TABLE IF NOT EXISTS query_stats (
    domain String,
    client_ip String,
    action LowCardinality(String),
    created_at DateTime64(3, 'UTC') DEFAULT now64(3)
) ENGINE = MergeTree
ORDER BY (created_at, domain)
`

type Client struct {
	conn ch.Conn
}

func Open(ctx context.Context, cfg Config) (*Client, error) {
	if err := ensureDatabase(ctx, cfg); err != nil {
		return nil, err
	}

	conn, err := ch.Open(&ch.Options{
		Addr: []string{cfg.Addr},
		Auth: ch.Auth{
			Database: cfg.Database,
			Username: cfg.User,
			Password: cfg.Password,
		},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &Client{conn: conn}, nil
}

func ensureDatabase(ctx context.Context, cfg Config) error {
	conn, err := ch.Open(&ch.Options{
		Addr: []string{cfg.Addr},
		Auth: ch.Auth{
			Database: "default",
			Username: cfg.User,
			Password: cfg.Password,
		},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := conn.Ping(ctx); err != nil {
		return err
	}
	return conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", cfg.Database))
}

func (c *Client) Migrate(ctx context.Context) error {
	return c.conn.Exec(ctx, createQueryStatsDDL)
}

func (c *Client) Conn() ch.Conn {
	return c.conn
}

func (c *Client) Close() error {
	return c.conn.Close()
}

type QueryEvent struct {
	Domain   string
	ClientIP string
	Action   string
}

func (c *Client) InsertEvents(ctx context.Context, events []QueryEvent) error {
	if len(events) == 0 {
		return nil
	}
	batch, err := c.conn.PrepareBatch(ctx, fmt.Sprintf(
		"INSERT INTO %s (domain, client_ip, action, created_at)", QueryStatsTable,
	))
	if err != nil {
		return err
	}
	now := time.Now()
	for _, e := range events {
		if err := batch.Append(e.Domain, e.ClientIP, e.Action, now); err != nil {
			return err
		}
	}
	return batch.Send()
}
