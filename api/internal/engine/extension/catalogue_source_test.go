package extension_test

import (
	"testing"

	domaincatalogue "github.com/char2cs/crowbar/api/internal/domain/catalogue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ catalogue.Source = (*extension.CatalogueSource)(nil)

func TestCatalogueSourceCatalogue(t *testing.T) {
	provided := registry.Offer{ID: "forge", Provides: []registry.Interface{{
		Ref:       "forge:review@1.0.0",
		Functions: []registry.Function{{Name: "open"}, {Name: "close"}},
		Events:    []registry.Event{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
	}}}
	tests := []catalogueCase{
		{name: "nothing declared lists no interface", want: []domaincatalogue.InterfaceView{}},
		{
			name:  "a declared provider lists its functions and events",
			offer: &provided,
			want: []domaincatalogue.InterfaceView{{
				Interface: "forge:review",
				Version:   "1.0.0",
				Provider:  "forge",
				Functions: []string{"open", "close"},
				Events:    []domaincatalogue.EventView{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type catalogueCase struct {
	name  string
	offer *registry.Offer
	want  []domaincatalogue.InterfaceView
}

func (c catalogueCase) check(t *testing.T) {
	r := newRig(t)
	if c.offer != nil {
		require.NoError(t, r.reg.Install(t.Context(), registry.Candidate{ID: c.offer.ID, Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
		require.NoError(t, r.reg.Declare(*c.offer))
	}

	got := extension.NewCatalogueSource(r.ext).Catalogue()

	assert.Equal(t, c.want, got.Interfaces)
	assert.Equal(t, r.ext.Catalogue().Revision, got.Revision)
}
