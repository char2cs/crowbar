package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCORS_PreflightShortCircuits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.POST("/x", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodOptions, "/x", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Headers", "X-Requested-With")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "PATCH")
	assert.Equal(t, "X-Requested-With", w.Header().Get("Access-Control-Allow-Headers"))
}

func TestCORS_ActualRequestReflectsOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.GET("/x", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "Origin", w.Header().Get("Vary"))
}

func TestCORS_ExposesDiffTruncatedHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.GET("/x", func(c *gin.Context) {
		c.Header("X-Crowbar-Diff-Truncated", "true")
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	req.Header.Set("Origin", "tauri://localhost")
	r.ServeHTTP(w, req)

	assert.Contains(t, w.Header().Get("Access-Control-Expose-Headers"), "X-Crowbar-Diff-Truncated")
}

func TestCORS_NoOriginPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.GET("/x", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORS_PreflightWithoutRequestHeadersFallsBack(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.POST("/x", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodOptions, "/x", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "Content-Type", w.Header().Get("Access-Control-Allow-Headers"))
}

func TestCORSHandler_GrantsWhatTheRouterGrants(t *testing.T) {
	gate := CORSHandler(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	serve := func(
		method string,
		origin string,
	) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), method, "/v0/projects", http.NoBody)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		gate.ServeHTTP(w, req)
		return w
	}

	allowed := serve(http.MethodGet, "tauri://localhost")
	preflight := serve(http.MethodOptions, "tauri://localhost")
	foreign := serve(http.MethodOptions, "https://evil.example")
	plain := serve(http.MethodGet, "")

	assert.Equal(t, http.StatusServiceUnavailable, allowed.Code)
	assert.Equal(t, "tauri://localhost", allowed.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, http.StatusNoContent, preflight.Code)
	assert.Contains(t, preflight.Header().Get("Access-Control-Allow-Methods"), "POST")
	assert.Equal(t, http.StatusForbidden, foreign.Code)
	assert.Empty(t, foreign.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, http.StatusServiceUnavailable, plain.Code)
	assert.Empty(t, plain.Header().Get("Access-Control-Allow-Origin"))
}

func serveCORS(
	t *testing.T,
	method string,
	target string,
	origin string,
	body string,
) (
	code int,
	reached bool,
	header http.Header,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())
	r.Handle(method, "/x", func(c *gin.Context) {
		reached = true
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "text/plain")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code, reached, w.Header()
}

func assertRefused(
	t *testing.T,
	method string,
	origin string,
) {
	t.Helper()
	code, reached, _ := serveCORS(t, method, "/x", origin, `{"name":"x"}`)

	assert.Equal(t, http.StatusForbidden, code)
	assert.False(t, reached, "the handler must not run for a disallowed origin")
}

func TestRegression_CORS_DisallowedOriginNeverReachesTheHandler(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	for _, method := range methods {
		t.Run("evil "+method, func(t *testing.T) {
			assertRefused(t, method, "http://evil.com")
		})
		t.Run("null "+method, func(t *testing.T) {
			assertRefused(t, method, "null")
		})
	}
}

func assertReaches(
	t *testing.T,
	origin string,
) {
	t.Helper()
	code, reached, _ := serveCORS(t, http.MethodPost, "https://daemon.example:3737/x", origin, "")

	assert.Equal(t, http.StatusOK, code)
	assert.True(t, reached)
}

func TestCORS_AllowedAndOriginlessRequestsReachTheHandler(t *testing.T) {
	for _, reqOrigin := range []string{"", "tauri://localhost", "http://localhost:5173", "https://daemon.example:3737"} {
		t.Run("origin "+reqOrigin, func(t *testing.T) {
			assertReaches(t, reqOrigin)
		})
	}
}

func TestCORS_DisallowedPreflightRejected(t *testing.T) {
	code, reached, header := serveCORS(t, http.MethodOptions, "/x", "http://evil.com", "")

	assert.Equal(t, http.StatusForbidden, code)
	assert.False(t, reached)
	assert.Empty(t, header.Get("Access-Control-Allow-Origin"))
}

func TestCORS_AllowedTauriOriginEchoed(t *testing.T) {
	_, _, header := serveCORS(t, http.MethodGet, "/x", "tauri://localhost", "")

	assert.Equal(t, "tauri://localhost", header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", header.Get("Access-Control-Allow-Credentials"))
}

type fakePolicy struct {
	allow bool
}

func (f fakePolicy) Allowed(
	string,
	string,
) bool {
	return f.allow
}

func TestAnswerCORS_FollowsThePolicy(t *testing.T) {
	cases := []struct {
		name     string
		allow    bool
		wantDone bool
		wantCode int
	}{
		{"policy refuses", false, true, http.StatusForbidden},
		{"policy allows a simple request", true, false, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", http.NoBody)
			req.Header.Set("Origin", "https://any.example")
			w := httptest.NewRecorder()

			done := answerCORS(fakePolicy{allow: tc.allow}, w, req)

			assert.Equal(t, tc.wantDone, done)
			assert.Equal(t, tc.wantCode, w.Code)
		})
	}
}
