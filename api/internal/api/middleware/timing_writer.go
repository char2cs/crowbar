package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const nanosPerMilli = 1e6

type timingWriter struct {
	gin.ResponseWriter

	start   time.Time
	stamped bool
}

func (w *timingWriter) WriteHeader(
	code int,
) {
	w.stamp()
	w.ResponseWriter.WriteHeader(code)
}

func (w *timingWriter) WriteHeaderNow() {
	w.stamp()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *timingWriter) Write(
	b []byte,
) (
	n int,
	err error,
) {
	w.stamp()
	return w.ResponseWriter.Write(b)
}

func (w *timingWriter) WriteString(
	s string,
) (
	n int,
	err error,
) {
	w.stamp()
	return w.ResponseWriter.WriteString(s)
}

func (w *timingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *timingWriter) stamp() {
	if w.stamped {
		return
	}
	w.stamped = true
	w.Header().Set(
		serverTimingHeader,
		fmt.Sprintf("total;dur=%.1f", float64(time.Since(w.start).Nanoseconds())/nanosPerMilli),
	)
}
