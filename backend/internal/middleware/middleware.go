// Package middleware holds cross cutting HTTP concerns.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/httpx"
	"memora/backend/internal/services"
)

const adminSessionKey = "admin_session"

// RequestLog logs method, path, status and latency. It intentionally leaves out
// client IP addresses and query strings.
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"ms", time.Since(start).Milliseconds())
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		c.Next()
	}
}

// LimitBody caps request bodies. Upload routes will use their own larger limit.
func LimitBody(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

// RateLimiter is a small fixed window limiter held in memory. Keys are never
// written to disk or to the database.
type RateLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string]*bucket
}

type bucket struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{max: max, window: window, buckets: map[string]*bucket{}}
	go func() {
		for range time.Tick(window) {
			rl.mu.Lock()
			now := time.Now()
			for k, b := range rl.buckets {
				if now.After(b.resetAt) {
					delete(rl.buckets, k)
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *RateLimiter) allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok || now.After(b.resetAt) {
		b = &bucket{resetAt: now.Add(rl.window)}
		rl.buckets[key] = b
	}
	b.count++
	return b.count <= rl.max, time.Until(b.resetAt)
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retry := rl.allow(c.ClientIP())
		if !ok {
			c.Header("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
			httpx.Fail(c, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Please wait a few minutes and try again.")
			return
		}
		c.Next()
	}
}

// AdminRequired checks the signed session cookie and, for state changing
// methods, the CSRF header.
func AdminRequired(auth *services.AdminAuth) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(services.AdminCookieName)
		if err != nil {
			httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "Sign in to continue.")
			return
		}
		sess, ok := auth.Parse(token)
		if !ok {
			httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "Your session has ended. Sign in again.")
			return
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if !auth.CSRFValid(sess, c.GetHeader("X-CSRF-Token")) {
				httpx.Fail(c, http.StatusForbidden, "csrf_invalid", "The request could not be verified. Reload the page and try again.")
				return
			}
		}
		c.Set(adminSessionKey, sess)
		c.Next()
	}
}

func AdminSessionFrom(c *gin.Context) services.AdminSession {
	v, _ := c.Get(adminSessionKey)
	s, _ := v.(services.AdminSession)
	return s
}

// RequireXHR rejects state changing requests that lack the custom header. Browsers
// do not let other sites add it without a CORS preflight, which this API never allows.
// Together with SameSite=Strict cookies it blocks cross site request forgery.
func RequireXHR() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-Requested-With") != "memora" {
			httpx.Fail(c, http.StatusForbidden, "csrf_invalid", "The request could not be verified. Reload the page and try again.")
			return
		}
		c.Next()
	}
}

// Maintenance blocks changes made by visitors while the site is paused. Reads
// keep working so pages can explain what is going on, and the admin API stays
// reachable so maintenance mode can be turned off again.
func Maintenance(enabled func(context.Context) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		p := c.Request.URL.Path
		if p == "/api/health" || strings.HasPrefix(p, "/api/admin") {
			c.Next()
			return
		}
		if enabled(c.Request.Context()) {
			httpx.Fail(c, http.StatusServiceUnavailable, "maintenance", "Memora is taking a short break for maintenance. Please try again soon.")
			return
		}
		c.Next()
	}
}
