package response

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPage_EscapesAndExplains(t *testing.T) {
	cases := []struct {
		name    string
		words   [2]string
		message string
		wantIn  string
		wantOut string
	}{
		{name: "escapes the message", words: [2]string{"Crowbar is updating your data", ""}, message: "step <1>", wantIn: "updating your data", wantOut: "<1>"},
		{name: "second line", words: [2]string{"Crowbar could not start.", "restart"}, message: "boom", wantIn: "could not start", wantOut: "unreachable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			Page(rec, tc.words, tc.message)

			assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Contains(t, rec.Body.String(), tc.wantIn)
			assert.NotContains(t, rec.Body.String(), tc.wantOut)
		})
	}
}
