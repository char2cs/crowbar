package idempotency

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordingWriterCapturesWhatItForwards(t *testing.T) {
	tests := []struct {
		name  string
		write func(*recordingWriter) error
		body  string
	}{
		{
			"write",
			func(w *recordingWriter) error {
				_, err := w.Write([]byte("ab"))
				return err
			},
			"ab",
		},
		{
			"write string",
			func(w *recordingWriter) error {
				_, err := w.WriteString("cd")
				return err
			},
			"cd",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			w := &recordingWriter{ResponseWriter: ctx.Writer}
			w.Header().Set(contentTypeHeader, "text/plain")
			w.WriteHeader(http.StatusAccepted)

			require.NoError(t, tt.write(w))

			got := w.response()
			assert.Equal(t, http.StatusAccepted, got.Status)
			assert.Equal(t, "text/plain", got.ContentType)
			assert.Equal(t, tt.body, string(got.Body))
			assert.Equal(t, tt.body, rec.Body.String())
			assert.Equal(t, http.ResponseWriter(ctx.Writer), w.Unwrap())
		})
	}
}
