package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func TestInteropCatalogue(t *testing.T) {
	tests := []struct {
		name      string
		directory fakeDirectory
		available bool
	}{
		{name: "enabled provider is listed available", directory: forgeDirectory(), available: true},
		{name: "disabled provider is listed unavailable", directory: offDirectory()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interop := contract.NewInterop(newContract(), tt.directory, approved(), &fakeProviders{})

			got := interop.Catalogue()

			require.Equal(t, []contract.InteropEntry{{
				Iface:     forge,
				Functions: []string{"pull-request-for"},
				Events:    []string{"forge.pr-changed"},
				Provider:  "git",
				Available: tt.available,
			}}, got)
		})
	}
}
