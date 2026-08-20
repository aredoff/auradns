package auraguard

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coredns/coredns/plugin"
	"github.com/coredns/coredns/request"
	"github.com/miekg/dns"

	"github.com/auradns/auradns/pkg/policy"
)

type Auraguard struct {
	Next plugin.Handler
	Path string

	mu       sync.RWMutex
	policy   policy.Policy
	modTime  time.Time
	fileSize int64

	logger *eventLogger
}

func (a *Auraguard) Name() string { return pluginName }

func (a *Auraguard) ServeDNS(ctx context.Context, w dns.ResponseWriter, r *dns.Msg) (int, error) {
	state := request.Request{W: w, Req: r}
	qtype := state.QType()
	if qtype != dns.TypeA && qtype != dns.TypeAAAA {
		return plugin.NextOrFailure(a.Name(), a.Next, ctx, w, r)
	}

	domain := strings.TrimSuffix(strings.ToLower(state.Name()), ".")
	clientIP := clientIPFromRequest(state)

	if err := a.loadPolicy(); err != nil && !os.IsNotExist(err) {
		return dns.RcodeServerFailure, err
	}

	a.mu.RLock()
	result := policy.Evaluate(state.Name(), a.policy)
	a.mu.RUnlock()

	action := "allowed"
	if result.Action == policy.ActionDeny {
		action = "blocked"
	}

	a.mu.RLock()
	logger := a.logger
	a.mu.RUnlock()
	if logger != nil && domain != "" {
		logger.log(chEvent{
			Domain:   domain,
			ClientIP: clientIP,
			Action:   action,
		})
	}

	if action == "blocked" {
		m := blockedReply(r, qtype)
		w.WriteMsg(m)
		return dns.RcodeSuccess, nil
	}

	return plugin.NextOrFailure(a.Name(), a.Next, ctx, w, r)
}

func clientIPFromRequest(state request.Request) string {
	host, _, err := net.SplitHostPort(state.IP())
	if err != nil {
		return state.IP()
	}
	return host
}

func blockedReply(req *dns.Msg, qtype uint16) *dns.Msg {
	m := new(dns.Msg)
	m.SetReply(req)
	m.Authoritative = true

	q := req.Question[0]
	hdr := dns.RR_Header{
		Name:   q.Name,
		Rrtype: qtype,
		Class:  dns.ClassINET,
		Ttl:    60,
	}

	switch qtype {
	case dns.TypeAAAA:
		m.Answer = []dns.RR{&dns.AAAA{Hdr: hdr, AAAA: net.ParseIP("::")}}
	default:
		m.Answer = []dns.RR{&dns.A{Hdr: hdr, A: net.IPv4(0, 0, 0, 0)}}
	}
	return m
}

func (a *Auraguard) loadPolicy() error {
	info, err := os.Stat(a.Path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(a.Path)
	if err != nil {
		return err
	}
	var p policy.Policy
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	a.mu.Lock()
	a.policy = p
	a.modTime = info.ModTime()
	a.fileSize = info.Size()
	a.mu.Unlock()
	return nil
}

func (a *Auraguard) reloadIfChanged() error {
	info, err := os.Stat(a.Path)
	if err != nil {
		if os.IsNotExist(err) {
			a.mu.Lock()
			a.policy = policy.Policy{}
			a.modTime = time.Time{}
			a.fileSize = 0
			a.mu.Unlock()
			return nil
		}
		return err
	}
	a.mu.RLock()
	current := a.modTime
	size := a.fileSize
	a.mu.RUnlock()
	if info.ModTime().Equal(current) && info.Size() == size {
		return nil
	}
	return a.loadPolicy()
}

func (a *Auraguard) watch(stop chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			_ = a.reloadIfChanged()
		}
	}
}

func (a *Auraguard) closeLogger() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.logger != nil {
		a.logger.close()
		a.logger = nil
	}
}
