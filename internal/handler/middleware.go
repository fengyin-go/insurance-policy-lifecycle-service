package handler

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"insurance/pkg/httpx"
)

// authMiddleware 鉴权中间件，校验 Authorization: Bearer <token>。
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			httpx.Unauthorized(w, "缺少 Authorization 请求头")
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			httpx.Unauthorized(w, "Authorization 格式错误")
			return
		}
		token := parts[1]
		expected := s.cfg.AuthToken
		if expected == "" {
			expected = "insurance-test-token"
		}
		if token != expected {
			httpx.Unauthorized(w, "Token 无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// tokenBucket 简单内存令牌桶。
type tokenBucket struct {
	mu       sync.Mutex
	tokens   int
	capacity int
	last     time.Time
	rate     time.Duration
}

func newTokenBucket(capacity int, rate time.Duration) *tokenBucket {
	return &tokenBucket{
		tokens:   capacity,
		capacity: capacity,
		last:     time.Now(),
		rate:     rate,
	}
}

func (tb *tokenBucket) allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(tb.last)
	add := int(elapsed / tb.rate)
	if add > 0 {
		tb.tokens += add
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.last = now
	}
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

func (s *Server) getIPBucket(ip string) *tokenBucket {
	s.ipMu.Lock()
	defer s.ipMu.Unlock()
	if b, ok := s.ipBuckets[ip]; ok {
		return b
	}
	b := newTokenBucket(60, time.Second)
	s.ipBuckets[ip] = b
	return b
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := r.Header.Get("X-Real-Ip"); xri != "" {
		return strings.TrimSpace(xri)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// rateLimitMiddleware 基于内存令牌桶的限流中间件。
func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.globalBucket.allow() {
			httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁（全局）")
			return
		}
		ip := clientIP(r)
		if ip != "" {
			if !s.getIPBucket(ip).allow() {
				httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁（IP）")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
