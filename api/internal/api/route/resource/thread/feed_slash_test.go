package thread_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestSlashCatalog(t *testing.T) {
	full := model.ProviderSlashCatalogView{
		ProviderID:   "claude",
		Completeness: "complete",
		Items: []model.ProviderSlashItemView{
			{ID: "compact", Kind: "builtin", Label: "/compact", InsertText: "/compact ", Source: "builtin", Terminal: true},
		},
		Warnings: []string{"slow"},
	}
	tests := []struct {
		name       string
		catalog    model.ProviderSlashCatalogView
		err        error
		wantStatus int
		wantBody   []string
	}{
		{
			"answers the provider catalogue", full, nil, http.StatusOK,
			[]string{`"providerId":"claude"`, `"insertText":"/compact "`, `"terminal":true`, `"warnings":["slow"]`},
		},
		{"reports a usecase failure", model.ProviderSlashCatalogView{}, errors.New("probe"), http.StatusInternalServerError, []string{"internal"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slash := &fakeSlash{catalog: tt.catalog, err: tt.err}
			engine := feedEngine(t, &fakeFeeds{}, &fakeArtifacts{}, slash)

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/slash-catalog", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			requireContainsAll(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, threadID, slash.asked)
		})
	}
}

func requireContainsAll(
	t *testing.T,
	body string,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		require.Contains(t, body, want)
	}
}
