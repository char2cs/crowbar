package idempotency

import (
	"bytes"
	"net/http"

	"github.com/gin-gonic/gin"
)

type recordingWriter struct {
	gin.ResponseWriter

	body bytes.Buffer
}

func (w *recordingWriter) Write(
	b []byte,
) (
	int,
	error,
) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *recordingWriter) WriteString(
	s string,
) (
	int,
	error,
) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func (w *recordingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *recordingWriter) response() storedResponse {
	return storedResponse{
		Status:      w.Status(),
		ContentType: w.Header().Get(contentTypeHeader),
		Body:        w.body.Bytes(),
	}
}
