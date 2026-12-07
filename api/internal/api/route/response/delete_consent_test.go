package response_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func deleteContext(
	t *testing.T,
	header string,
) *gin.Context {
	t.Helper()
	ctx, _ := newContext(t)
	ctx.Request = httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/", http.NoBody)
	ctx.Request.Header.Set(response.DiscardWorkHeader, header)
	return ctx
}

func TestDeleteConsentOf(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   operation.DeleteConsent
	}{
		{name: "absent", header: "", want: operation.KeepWorkAtRisk},
		{name: "one", header: "1", want: operation.KeepWorkAtRisk},
		{name: "false", header: "false", want: operation.KeepWorkAtRisk},
		{name: "upper case", header: "TRUE", want: operation.KeepWorkAtRisk},
		{name: "true", header: "true", want: operation.DiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, response.DeleteConsentOf(deleteContext(t, tt.header)))
		})
	}
}
