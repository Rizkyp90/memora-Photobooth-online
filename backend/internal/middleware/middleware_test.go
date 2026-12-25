package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/config"
	"memora/backend/internal/services"
)

func TestAdminRequiredAndCSRF(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth, err := services.NewAdminAuth(&config.Config{AdminUsername: "a", AdminPassword: "pw", SessionSecret: "0123456789abcdef0123456789abcdef", AdminSessionHours: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	g := r.Group("/x", AdminRequired(auth))
	g.GET("/", func(c *gin.Context) { c.String(200, "ok") })
	g.POST("/", func(c *gin.Context) { c.String(200, "ok") })

	tok, sess, _ := auth.Issue()
	do := func(method, cookie, csrf string) int {
		req := httptest.NewRequest(method, "/x/", nil)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: services.AdminCookieName, Value: cookie})
		}
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	if c := do("GET", "", ""); c != 401 {
		t.Errorf("no cookie: %d", c)
	}
	if c := do("GET", "bad", ""); c != 401 {
		t.Errorf("bad cookie: %d", c)
	}
	if c := do("GET", tok, ""); c != 200 {
		t.Errorf("valid GET: %d", c)
	}
	if c := do("POST", tok, ""); c != 403 {
		t.Errorf("POST without csrf: %d", c)
	}
	if c := do("POST", tok, auth.CSRFToken(sess)); c != 200 {
		t.Errorf("POST with csrf: %d", c)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if ok, _ := rl.allow("k"); !ok {
			t.Fatal("blocked too early")
		}
	}
	if ok, _ := rl.allow("k"); ok {
		t.Fatal("fourth attempt should be blocked")
	}
	if ok, _ := rl.allow("other"); !ok {
		t.Fatal("keys must be independent")
	}
}
