package untrusted_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response/untrusted"
)

const sandbox = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

func newContext(
	tb testing.TB,
) (
	*gin.Context,
	*httptest.ResponseRecorder,
) {
	tb.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	return ctx, rec
}

func TestSetHeaders(t *testing.T) {
	ctx, rec := newContext(t)

	untrusted.SetHeaders(ctx, "text/html")

	assert.Equal(t, "attachment", rec.Header().Get("Content-Disposition"))
	assert.Empty(t, rec.Body.Bytes())
}
