package httpapi

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type rateLimitEntry struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type rateLimiter struct {
	mu             sync.Mutex
	clients        map[string]rateLimitEntry
	refillPerSec   float64
	burst          float64
	window         time.Duration
	lastCleanup    time.Time
	maxClientEntry int
}

func middlewareRateLimit(requests int, window time.Duration, burst int) func(http.Handler) http.Handler {
	limiter := &rateLimiter{
		clients:        make(map[string]rateLimitEntry),
		refillPerSec:   float64(requests) / window.Seconds(),
		burst:          float64(burst),
		window:         window,
		maxClientEntry: 10000,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r.RemoteAddr)
			allowed, retryAfter := limiter.allow(ip, time.Now())
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retryAfter.Seconds()))))
				responderError(w, http.StatusTooManyRequests, "limite_excedido", "Se superó el límite de solicitudes")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (l *rateLimiter) allow(ip string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.window {
		l.removeExpired(now)
		l.lastCleanup = now
	}

	entry, exists := l.clients[ip]
	if !exists {
		if len(l.clients) >= l.maxClientEntry {
			l.removeExpired(now)
		}
		if len(l.clients) >= l.maxClientEntry {
			return false, l.window
		}
		entry = rateLimitEntry{tokens: l.burst, lastRefill: now}
	}

	entry.tokens = math.Min(l.burst, entry.tokens+now.Sub(entry.lastRefill).Seconds()*l.refillPerSec)
	entry.lastRefill = now
	entry.lastSeen = now
	if entry.tokens < 1 {
		l.clients[ip] = entry
		return false, time.Duration((1 - entry.tokens) / l.refillPerSec * float64(time.Second))
	}

	entry.tokens--
	l.clients[ip] = entry
	return true, 0
}

func (l *rateLimiter) removeExpired(now time.Time) {
	for ip, entry := range l.clients {
		if now.Sub(entry.lastSeen) >= l.window {
			delete(l.clients, ip)
		}
	}
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}
