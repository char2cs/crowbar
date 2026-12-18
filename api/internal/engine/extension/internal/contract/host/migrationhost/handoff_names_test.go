package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost/migrationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
)

var _ threadport.Handoffs = (*migrationhost.HandoffNames)(nil)

func TestHandoffNames(t *testing.T) {
	tests := []struct {
		name   string
		puts   map[string]string
		owner  domain.ExtensionID
		thread domain.ThreadID
		fail   error
		want   bool
	}{
		{name: "a kept key naming the thread", puts: map[string]string{"t-1": "v"}, owner: storagetest.Owner, thread: "t-1", want: true},
		{name: "another thread", puts: map[string]string{"t-1": "v"}, owner: storagetest.Owner, thread: "t-2", want: false},
		{name: "another owner's records", puts: map[string]string{"t-1": "v"}, owner: "other", thread: "t-1", want: false},
		{name: "nothing kept", owner: storagetest.Owner, thread: "t-1", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewStore(migrationtest.NewMemoryRecords())
			require.NoError(t, putAll(store, tt.puts))

			got := migrationhost.NewHandoffNames(store).Names(context.Background(), tt.owner, tt.thread)

			require.Equal(t, tt.want, got)
		})
	}
}

func TestHandoffNamesAreFalseWhenTheStoreFails(t *testing.T) {
	records := migrationtest.NewMemoryRecords()
	records.Failure = errors.New("store down")

	got := migrationhost.NewHandoffNames(migrationhost.NewStore(records)).Names(context.Background(), storagetest.Owner, "t-1")

	require.False(t, got)
}
