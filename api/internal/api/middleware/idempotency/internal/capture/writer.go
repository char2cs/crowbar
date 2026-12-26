package capture

import (
	"bytes"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Writer struct {
	gin.ResponseWriter

	body bytes.Buffer
}

func (w *Writer) Write(
	b []byte,
) (
	int,
	error,
) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *Writer) WriteString(
	s string,
) (
	int,
	error,
) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func (w *Writer) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *Writer) Response() Response {
	return Response{
		Status:      w.Status(),
		ContentType: w.Header().Get(ContentTypeHeader),
		Body:        w.body.Bytes(),
	}
}
