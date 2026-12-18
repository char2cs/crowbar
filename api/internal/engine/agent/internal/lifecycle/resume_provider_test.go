package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestResumeProviderLastActive(t *testing.T) {
	records := &fakeRecords{records: map[string]record.Record{
		"has":   {ID: "has", ProviderID: "codex"},
		"empty": {ID: "empty"},
	}}
	tests := []struct {
		name    string
		id      string
		want    string
		wantErr bool
	}{
		{name: "recorded provider", id: "has", want: "codex"},
		{name: "no provider recorded", id: "empty", wantErr: true},
		{name: "unknown thread", id: "none", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := lifecycle.NewResumeProvider(records).LastActive(context.Background(), tc.id)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestResumeProviderLastActiveUnknownIsTyped(t *testing.T) {
	records := &fakeRecords{records: map[string]record.Record{"empty": {ID: "empty"}}}
	_, err := lifecycle.NewResumeProvider(records).LastActive(context.Background(), "empty")
	require.ErrorIs(t, err, lifecycle.ErrChatProviderUnknown)
}
