package response_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

func TestWriteUpgradeRequired(t *testing.T) {
	ctx, rec := newContext(t)

	response.WriteUpgradeRequired(ctx)

	assert.Equal(t, http.StatusUpgradeRequired, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"Update Crowbar on this host"}`, rec.Body.String())
	assert.Empty(t, ctx.Errors)
}
