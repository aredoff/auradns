package auraguard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	logBufferSize = 4096
	flushInterval = time.Second
	flushBatch    = 256
)

type chConfig struct {
	URL      string
	Database string
	User     string
	Password string
}

func chConfigFromEnv() chConfig {
	addr := envOr("CLICKHOUSE_ADDR", "clickhouse:9000")
	host := strings.Split(addr, ":")[0]
	httpPort := envOr("CLICKHOUSE_HTTP_PORT", "8123")
	return chConfig{
		URL:      fmt.Sprintf("http://%s:%s", host, httpPort),
		Database: envOr("CLICKHOUSE_DB", "auradns"),
		User:     envOr("CLICKHOUSE_USER", "auradns"),
		Password: envOr("CLICKHOUSE_PASSWORD", "auradns"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type chEvent struct {
	Domain   string `json:"domain"`
	ClientIP string `json:"client_ip"`
	Action   string `json:"action"`
}

type httpWriter struct {
	cfg    chConfig
	client *http.Client
}

func newHTTPWriter(cfg chConfig) *httpWriter {
	return &httpWriter{
		cfg: cfg,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (w *httpWriter) migrate(ctx context.Context) error {
	queries := []string{
		fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", w.cfg.Database),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.query_stats (
    domain String,
    client_ip String,
    action LowCardinality(String),
    created_at DateTime64(3, 'UTC') DEFAULT now64(3)
) ENGINE = MergeTree
ORDER BY (created_at, domain)`, w.cfg.Database),
	}
	for _, q := range queries {
		if err := w.exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func (w *httpWriter) exec(ctx context.Context, query string) error {
	u, err := url.Parse(w.cfg.URL)
	if err != nil {
		return err
	}
	q := u.Query()
	q.Set("query", query)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return err
	}
	w.setAuth(req)
	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("clickhouse exec: status %d", resp.StatusCode)
	}
	return nil
}

func (w *httpWriter) insert(ctx context.Context, events []chEvent) error {
	if len(events) == 0 {
		return nil
	}

	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	for _, e := range events {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}

	u, err := url.Parse(w.cfg.URL)
	if err != nil {
		return err
	}
	q := u.Query()
	q.Set("query", fmt.Sprintf(
		"INSERT INTO %s.query_stats (domain, client_ip, action) FORMAT JSONEachRow",
		w.cfg.Database,
	))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	w.setAuth(req)

	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("clickhouse insert: status %d", resp.StatusCode)
	}
	return nil
}

func (w *httpWriter) setAuth(req *http.Request) {
	if w.cfg.User != "" {
		req.SetBasicAuth(w.cfg.User, w.cfg.Password)
	}
}

type eventLogger struct {
	ch     chan chEvent
	writer *httpWriter
	wg     sync.WaitGroup
	stop   chan struct{}
}

func newEventLogger(writer *httpWriter) *eventLogger {
	l := &eventLogger{
		ch:     make(chan chEvent, logBufferSize),
		writer: writer,
		stop:   make(chan struct{}),
	}
	l.wg.Add(1)
	go l.run()
	return l
}

func (l *eventLogger) log(event chEvent) {
	select {
	case l.ch <- event:
	default:
	}
}

func (l *eventLogger) close() {
	close(l.stop)
	l.wg.Wait()
}

func (l *eventLogger) run() {
	defer l.wg.Done()

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	pending := make([]chEvent, 0, flushBatch)
	flush := func() {
		if len(pending) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := l.writer.insert(ctx, pending); err != nil {
			log.Printf("auraguard: clickhouse insert failed: %v", err)
		}
		cancel()
		pending = pending[:0]
	}

	for {
		select {
		case <-l.stop:
			for {
				select {
				case e := <-l.ch:
					pending = append(pending, e)
				default:
					flush()
					return
				}
			}
		case e := <-l.ch:
			pending = append(pending, e)
			if len(pending) >= flushBatch {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
