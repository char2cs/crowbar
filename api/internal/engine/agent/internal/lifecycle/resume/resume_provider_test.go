package resume_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

func TestResumeProviderLastActive(t *testing.T) {
	records := &preparefix.FakeRecords{Records: map[string]record.Record{
		"has":   {ID: "has", ProviderID: "codex"},
		"empty": {ID: "empty"},
	}}
	tests := []struct {
		name    string
		Id      string
		want    string
		wantErr bool
	}{
		{name: "recorded provider", Id: "has", want: "codex"},
		{name: "no provider recorded", Id: "empty", wantErr: true},
		{name: "unknown thread", Id: "none", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resume.NewProvider(records).LastActive(context.Background(), tc.Id)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestResumeProviderLastActiveUnknownIsTyped(t *testing.T) {
	records := &preparefix.FakeRecords{Records: map[string]record.Record{"empty": {ID: "empty"}}}
	_, err := resume.NewProvider(records).LastActive(context.Background(), "empty")
	require.ErrorIs(t, err, resume.ErrChatProviderUnknown)
}
