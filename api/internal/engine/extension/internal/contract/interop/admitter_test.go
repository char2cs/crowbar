package interop_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
)

func TestNewAdmitter(t *testing.T) {
	tests := []struct {
		name       string
		subscriber extension.ID
		want       bool
	}{
		{name: "the holder of the use grant", subscriber: "deploy", want: true},
		{name: "a stranger to the interface", subscriber: "stranger"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			admitter := interop.NewAdmitter(forgeDirectory(), approved(), &fakeProviders{}, func(extension.ID) {})

			got, err := admitter.Admits(context.Background(), tt.subscriber, "forge.pr-changed")

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
