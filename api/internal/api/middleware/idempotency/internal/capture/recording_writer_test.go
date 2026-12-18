package capture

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
		write func(*Writer) error
		body  string
	}{
		{
			"write",
			func(w *Writer) error {
				_, err := w.Write([]byte("ab"))
				return err
			},
			"ab",
		},
		{
			"write string",
			func(w *Writer) error {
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
			w := &Writer{ResponseWriter: ctx.Writer}
			w.Header().Set(ContentTypeHeader, "text/plain")
			w.WriteHeader(http.StatusAccepted)

			require.NoError(t, tt.write(w))

			got := w.Response()
			assert.Equal(t, http.StatusAccepted, got.Status)
			assert.Equal(t, "text/plain", got.ContentType)
			assert.Equal(t, tt.body, string(got.Body))
			assert.Equal(t, tt.body, rec.Body.String())
			assert.Equal(t, http.ResponseWriter(ctx.Writer), w.Unwrap())
		})
	}
}
