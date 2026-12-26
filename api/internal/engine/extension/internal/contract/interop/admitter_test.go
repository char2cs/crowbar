package interop_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
)

type admitCase struct {
	name       string
	subscriber extension.ID
	want       bool
}

func TestNewAdmitter(t *testing.T) {
	tests := []admitCase{
		{name: "the holder of the use grant", subscriber: "deploy", want: true},
		{name: "a stranger to the interface", subscriber: "stranger"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func uncounted(
	extension.ID,
) {
}

func (tt admitCase) check(t *testing.T) {
	admitter := interop.NewAdmitter(forgeDirectory(), approved(), &fakeProviders{}, uncounted)

	got, err := admitter.Admits(context.Background(), tt.subscriber, "forge.pr-changed")

	require.NoError(t, err)
	require.Equal(t, tt.want, got)
}
