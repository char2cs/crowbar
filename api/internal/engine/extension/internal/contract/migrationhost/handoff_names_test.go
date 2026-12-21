package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
)

var _ threadport.ThreadsHandoffs = (*migrationhost.HandoffNames)(nil)

func TestHandoffNames(t *testing.T) {
	tests := []struct {
		name   string
		puts   map[string]string
		owner  extension.ID
		thread thread.ID
		fail   error
		want   bool
	}{
		{name: "a kept key naming the thread", puts: map[string]string{"t-1": "v"}, owner: owner, thread: "t-1", want: true},
		{name: "another thread", puts: map[string]string{"t-1": "v"}, owner: owner, thread: "t-2", want: false},
		{name: "another owner's records", puts: map[string]string{"t-1": "v"}, owner: "other", thread: "t-1", want: false},
		{name: "nothing kept", owner: owner, thread: "t-1", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewMigrationStore(newMemoryRecords())
			require.NoError(t, putAll(store, tt.puts))

			got := migrationhost.NewHandoffNames(store).Names(context.Background(), tt.owner, tt.thread)

			require.Equal(t, tt.want, got)
		})
	}
}

func TestHandoffNamesAreFalseWhenTheStoreFails(t *testing.T) {
	records := newMemoryRecords()
	records.failure = errors.New("store down")

	got := migrationhost.NewHandoffNames(migrationhost.NewMigrationStore(records)).Names(context.Background(), owner, "t-1")

	require.False(t, got)
}
