package bootgate

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWriteJSON(t *testing.T) {
	cases := []struct {
		name       string
		body       any
		wantStatus int
		wantBody   string
	}{
		{name: "encodable", body: map[string]int{"a": 1}, wantStatus: http.StatusOK, wantBody: `{"a":1}`},
		{name: "unencodable", body: make(chan int), wantStatus: http.StatusInternalServerError, wantBody: unencodable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			writeJSON(rec, http.StatusOK, tc.body)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantBody, rec.Body.String())
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		})
	}
}
