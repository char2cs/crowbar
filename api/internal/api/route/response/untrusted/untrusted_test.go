package untrusted_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestWrite(t *testing.T) {
	tests := []struct {
		contentType string
		disposition string
		policy      string
	}{
		{contentType: "image/png", disposition: "inline"},
		{contentType: "image/jpeg", disposition: "inline"},
		{contentType: "video/mp4", disposition: "inline"},
		{contentType: "audio/mpeg", disposition: "inline"},
		{contentType: "application/pdf", disposition: "inline"},
		{contentType: "image/svg+xml", disposition: "attachment", policy: sandbox},
		{contentType: "text/html; charset=utf-8", disposition: "attachment", policy: sandbox},
		{contentType: "text/xml; charset=utf-8", disposition: "attachment", policy: sandbox},
		{contentType: "application/javascript", disposition: "attachment", policy: sandbox},
		{contentType: "text/plain; charset=utf-8", disposition: "attachment", policy: sandbox},
		{contentType: "application/octet-stream", disposition: "attachment", policy: sandbox},
		{contentType: "not a media type", disposition: "attachment", policy: sandbox},
	}
	for _, tt := range tests {
		t.Run(tt.contentType, func(t *testing.T) {
			ctx, rec := newContext(t)

			untrusted.Write(ctx, tt.contentType, []byte("body"))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "body", rec.Body.String())
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Equal(t, tt.disposition, rec.Header().Get("Content-Disposition"))
			assert.Equal(t, tt.policy, rec.Header().Get("Content-Security-Policy"))
		})
	}
}

func TestSetHeaders(t *testing.T) {
	ctx, rec := newContext(t)

	untrusted.SetHeaders(ctx, "text/html")

	assert.Equal(t, "attachment", rec.Header().Get("Content-Disposition"))
	assert.Empty(t, rec.Body.Bytes())
}
