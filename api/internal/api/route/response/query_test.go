package response_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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

func TestWriteQuery(t *testing.T) {
	tests := []struct {
		name       string
		write      func(c *gin.Context)
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ok with an object",
			write:      func(c *gin.Context) { response.WriteQueryOK(c, map[string]any{"hello": "world"}) },
			wantStatus: http.StatusOK,
			wantBody:   `{"success":true,"data":{"hello":"world"}}`,
		},
		{
			name:       "ok with nil data omits data",
			write:      func(c *gin.Context) { response.WriteQueryOK(c, nil) },
			wantStatus: http.StatusOK,
			wantBody:   `{"success":true}`,
		},
		{
			name:       "custom status with a list",
			write:      func(c *gin.Context) { response.WriteQueryWithStatus(c, http.StatusPartialContent, []string{"a", "b"}) },
			wantStatus: http.StatusPartialContent,
			wantBody:   `{"success":true,"data":["a","b"]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, rec := newContext(t)

			tt.write(ctx)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.JSONEq(t, tt.wantBody, rec.Body.String())
		})
	}
}

func TestWriteNoContent(t *testing.T) {
	ctx, rec := newContext(t)

	response.WriteNoContent(ctx)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.Bytes())
}

func FuzzWriteEnvelope_RequestBody(f *testing.F) {
	f.Add([]byte(`{"a":1}`))
	f.Add([]byte(""))
	f.Add([]byte{0xff, 0xfe, 0x00})
	f.Fuzz(func(
		t *testing.T,
		body []byte,
	) {
		ctx, rec := newContext(t)
		ctx.Request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body))
		raw, err := ctx.GetRawData()
		require.NoError(t, err)

		response.WriteQueryOK(ctx, string(raw))

		var env response.Envelope
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
		assert.True(t, env.Success)

		failed, failedRec := newContext(t)
		response.WriteErr(failed, http.StatusBadRequest, string(raw))

		var failure response.Envelope
		require.NoError(t, json.Unmarshal(failedRec.Body.Bytes(), &failure))
		assert.False(t, failure.Success)
		assert.Equal(t, problem.InvalidArgument, failure.Code)
	})
}
