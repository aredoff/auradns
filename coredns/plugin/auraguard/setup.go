package auraguard

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/coredns/caddy"
	"github.com/coredns/coredns/core/dnsserver"
	"github.com/coredns/coredns/plugin"
)

const pluginName = "auraguard"

const loggerRetryInterval = 5 * time.Second

func init() { plugin.Register(pluginName, setup) }

func setup(c *caddy.Controller) error {
	a, err := auraguardParse(c)
	if err != nil {
		return plugin.Error(pluginName, err)
	}

	stop := make(chan struct{})
	loggerStop := make(chan struct{})

	if err := initClickHouseLogger(a); err != nil {
		log.Printf("auraguard: clickhouse unavailable: %v", err)
		go a.retryClickHouseLogger(loggerStop)
	}

	c.OnStartup(func() error {
		go a.watch(stop)
		return nil
	})
	c.OnShutdown(func() error {
		close(stop)
		close(loggerStop)
		a.closeLogger()
		return nil
	})

	dnsserver.GetConfig(c).AddPlugin(func(next plugin.Handler) plugin.Handler {
		a.Next = next
		return a
	})
	return nil
}

func initClickHouseLogger(a *Auraguard) error {
	cfg := chConfigFromEnv()
	writer := newHTTPWriter(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := writer.migrate(ctx); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.logger != nil {
		return nil
	}
	a.logger = newEventLogger(writer)
	return nil
}

func (a *Auraguard) retryClickHouseLogger(stop chan struct{}) {
	ticker := time.NewTicker(loggerRetryInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			a.mu.RLock()
			hasLogger := a.logger != nil
			a.mu.RUnlock()
			if hasLogger {
				return
			}
			if err := initClickHouseLogger(a); err != nil {
				log.Printf("auraguard: clickhouse unavailable: %v", err)
				continue
			}
			log.Printf("auraguard: clickhouse logger connected")
			return
		}
	}
}

func auraguardParse(c *caddy.Controller) (*Auraguard, error) {
	var path string

	for c.Next() {
		if !c.NextArg() {
			return nil, c.ArgErr()
		}
		if path != "" {
			return nil, c.Errf("multiple policy files are not supported")
		}
		path = c.Val()
		if len(c.RemainingArgs()) != 0 {
			return nil, c.ArgErr()
		}
	}

	if path == "" {
		return nil, c.ArgErr()
	}

	a := &Auraguard{Path: path}
	if err := a.loadPolicy(); err != nil && !os.IsNotExist(err) {
		return nil, c.Err(err.Error())
	}
	return a, nil
}
