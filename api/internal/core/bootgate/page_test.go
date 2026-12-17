package bootgate

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWritePage_EscapesAndExplainsEachState(t *testing.T) {
	cases := []struct {
		name    string
		report  Report
		wantIn  string
		wantOut string
	}{
		{name: "migrating", report: Report{State: StateMigrating, Message: "step <1>"}, wantIn: "updating your data", wantOut: "<1>"},
		{name: "halted", report: Report{State: StateHalted, Message: "boom"}, wantIn: "could not start", wantOut: "unreachable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			writePage(rec, tc.report)

			assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Contains(t, rec.Body.String(), tc.wantIn)
			assert.NotContains(t, rec.Body.String(), tc.wantOut)
		})
	}
}

func TestPageWords_UnknownStateIsEmpty(t *testing.T) {
	assert.Equal(t, [2]string{}, pageWords(State("other")))
}
