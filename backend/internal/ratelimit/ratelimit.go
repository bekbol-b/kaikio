// Package ratelimit counts attempts per key (an IP or an email) in fixed
// time windows. Counters live in memory: there is one API process, and a
// restart only gives an attacker one fresh window.
package ratelimit

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Limiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu        sync.Mutex
	windows   map[string]*window
	lastSweep time.Time
}

type window struct {
	start time.Time
	count int
}

// New allows limit attempts per key in each window.
func New(limit int, per time.Duration) *Limiter {
	return &Limiter{limit: limit, window: per, now: time.Now, windows: map[string]*window{}}
}

// Allow records an attempt for key. When the key is over its limit it
// returns false and how long until the window resets.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	return l.check(key, true)
}

// Check is Allow without recording the attempt. Together with Fail it
// counts only failed attempts, so successful logins never use up the limit.
func (l *Limiter) Check(key string) (bool, time.Duration) {
	return l.check(key, false)
}

// Fail records a failed attempt for key.
func (l *Limiter) Fail(key string) {
	l.check(key, true)
}

func (l *Limiter) check(key string, record bool) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)

	w := l.windows[key]
	if w == nil || now.Sub(w.start) >= l.window {
		w = &window{start: now}
		l.windows[key] = w
	}
	if w.count >= l.limit {
		return false, w.start.Add(l.window).Sub(now)
	}
	if record {
		w.count++
	}
	return true, 0
}

// sweep drops expired windows once per window, so the map doesn't grow with
// every IP that ever tried.
func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.window {
		return
	}
	l.lastSweep = now
	for k, w := range l.windows {
		if now.Sub(w.start) >= l.window {
			delete(l.windows, k)
		}
	}
}

// ClientIP is the visitor's address. Production traffic comes through
// Cloudflare Tunnel and nginx, so RemoteAddr is always nginx; Cloudflare
// puts the real address in CF-Connecting-IP and nginx in X-Real-IP.
func ClientIP(r *http.Request) string {
	for _, h := range []string{"CF-Connecting-IP", "X-Real-IP"} {
		if ip := strings.TrimSpace(r.Header.Get(h)); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
