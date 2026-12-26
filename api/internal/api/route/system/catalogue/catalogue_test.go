package catalogue_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
)

const catalogueURL = "/v1/catalogue"

type fakeSource struct {
	view catalogue.View
}

func (f fakeSource) Catalogue() catalogue.View {
	return f.view
}

type envelope struct {
	Success bool           `json:"success"`
	Data    catalogue.View `json:"data"`
}

func serve(
	t *testing.T,
	source catalogue.Source,
) (
	got envelope,
) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	catalogue.Register(r.Group("/v1"), source)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, catalogueURL, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	return got
}

func TestRegister_PublishesCatalogue(t *testing.T) {
	schema := json.RawMessage(`{"type":"object"}`)
	tests := []struct {
		name string
		view catalogue.View
	}{
		{
			name: "empty catalogue lists no interfaces",
			view: catalogue.View{Revision: 4, Interfaces: []catalogue.InterfaceView{}},
		},
		{
			name: "available provider with functions and events",
			view: catalogue.View{Revision: 7, Interfaces: []catalogue.InterfaceView{{
				Interface: "crowbar:forge/hosting",
				Version:   "1.0.0",
				Provider:  "git",
				Available: true,
				Functions: []string{"pull-request-for"},
				Events:    []catalogue.EventView{{Name: "pr-changed", Schema: schema}},
			}}},
		},
		{
			name: "provider off is listed unavailable",
			view: catalogue.View{Interfaces: []catalogue.InterfaceView{{
				Interface: "crowbar:forge/hosting",
				Version:   "1.0.0",
				Provider:  "git",
				Functions: []string{"pull-request-for"},
				Events:    []catalogue.EventView{},
			}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := serve(t, fakeSource{view: tt.view})

			assert.True(t, got.Success)
			assert.Equal(t, tt.view, got.Data)
		})
	}
}
