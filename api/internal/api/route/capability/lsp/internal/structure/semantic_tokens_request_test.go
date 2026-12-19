package structure_test

import (
	"net/http"
	"testing"
)

func TestSemanticTokensRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "previous result id is optional", method: http.MethodPost, path: "/semanticTokens", body: `{"path":"a.go"}`, status: http.StatusOK, data: "null"},
		{name: "with previous result id", method: http.MethodPost, path: "/semanticTokens", body: `{"path":"a.go","previousResultId":"r1"}`, status: http.StatusOK, data: "null"},
		{name: "path is required", method: http.MethodPost, path: "/semanticTokens", body: `{"previousResultId":"r1"}`, status: http.StatusBadRequest},
	})
}
