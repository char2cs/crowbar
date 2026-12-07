package console_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/console"
	"github.com/char2cs/crowbar/api/internal/core/logring"
)

func TestRegister_WithoutARingIsNotMounted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	console.Register(r.Group("/"), nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, logsPath, nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestRegister_WithARingMountsTheLogTail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	console.Register(r.Group("/"), logring.New())
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, logsPath, nil))

	assert.NotEqual(t, http.StatusNotFound, rec.Code)
}
