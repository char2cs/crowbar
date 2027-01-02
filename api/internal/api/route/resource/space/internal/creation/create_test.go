package creation_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		headers    map[string]string
		wantStatus int
		wantBody   string
	}{
		{name: "key becomes the id", body: `{"name":" Docs ","path":"/docs"}`, headers: map[string]string{"Idempotency-Key": "k-1"}, wantStatus: http.StatusCreated, wantBody: `"id":"k-1","name":"Docs","root":"/docs"`},
		{name: "no key mints an id", body: `{"name":"Docs","path":"/docs"}`, wantStatus: http.StatusCreated, wantBody: `"name":"Docs"`},
		{name: "a theme comes along", body: `{"name":"Docs","path":"/docs","theme":"{}"}`, wantStatus: http.StatusCreated, wantBody: `"theme":"{}"`},
		{name: "a damaged theme is invalid", body: `{"name":"Docs","path":"/docs","theme":"{"}`, wantStatus: http.StatusBadRequest, wantBody: "this theme is damaged"},
		{name: "blank name is invalid", body: `{"name":"  ","path":"/docs"}`, wantStatus: http.StatusBadRequest, wantBody: "space name is empty"},
		{name: "relative path is invalid", body: `{"name":"Docs","path":"docs"}`, wantStatus: http.StatusBadRequest, wantBody: "absolute path"},
		{name: "missing path is invalid", body: `{"name":"Docs"}`, wantStatus: http.StatusBadRequest, wantBody: "absolute path"},
		{name: "malformed body is invalid", body: `{`, wantStatus: http.StatusBadRequest, wantBody: `"success":false`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newFixture(t).serveWith(t, http.MethodPost, "/spaces", tt.body, tt.headers)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
