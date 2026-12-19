package enabled_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func slotted(
	id string,
	slots ...string,
) contribution.Entry {
	return contribution.Entry{ID: id, Contributions: contribution.Set{Slots: slots}}
}

func TestFootersListsEnabledExtensionsDeclaringTheSlotInEnableOrder(t *testing.T) {
	tests := []struct {
		name    string
		entries []contribution.Entry
		want    []domainextension.ID
	}{
		{"in enable order", []contribution.Entry{slotted("beta", "new-thread.footer"), slotted("alpha", "new-thread.footer")}, []domainextension.ID{"beta", "alpha"}},
		{"an extension without the slot", []contribution.Entry{slotted("alpha"), slotted("beta", "new-thread.footer")}, []domainextension.ID{"beta"}},
		{"nothing enabled", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := enabling(t, tt.entries...).Footers(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDeclaresFooter(t *testing.T) {
	tests := []struct {
		name      string
		entries   []contribution.Entry
		extension domainextension.ID
		want      bool
	}{
		{"an enabled extension declaring the slot", []contribution.Entry{slotted("alpha", "new-thread.footer")}, "alpha", true},
		{"an enabled extension without the slot", []contribution.Entry{slotted("alpha")}, "alpha", false},
		{"a disabled extension", nil, "alpha", false},
		{"an unknown extension", []contribution.Entry{slotted("alpha", "new-thread.footer")}, "ghost", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := enabling(t, tt.entries...).DeclaresFooter(context.Background(), tt.extension)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
