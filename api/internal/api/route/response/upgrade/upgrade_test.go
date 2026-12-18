package upgrade_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response/upgrade"
)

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

func TestRequired(t *testing.T) {
	ctx, rec := newContext(t)

	upgrade.Required(ctx)

	assert.Equal(t, http.StatusUpgradeRequired, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"Update Crowbar on this host"}`, rec.Body.String())
	assert.Empty(t, ctx.Errors)
}
