package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
)

func TestHandoffNames(t *testing.T) {
	tests := []struct {
		name   string
		puts   map[string]string
		owner  extension.ID
		thread thread.ID
		fail   error
		want   bool
	}{
		{name: "a kept key naming the thread", puts: map[string]string{"move/repo:/work/app/t-1": "v"}, owner: owner, thread: "t-1", want: true},
		{name: "another thread", puts: map[string]string{"move/repo:/work/app/t-1": "v"}, owner: owner, thread: "t-2", want: false},
		{name: "another owner's records", puts: map[string]string{"move/repo:/work/app/t-1": "v"}, owner: "other", thread: "t-1", want: false},
		{name: "a thread id that only ends the recorded one", puts: map[string]string{"move/repo:/work/app/at-1": "v"}, owner: owner, thread: "t-1", want: false},
		{name: "a record that moves nothing", puts: map[string]string{"locks/repo:/work/t-1": "v"}, owner: owner, thread: "t-1", want: false},
		{name: "nothing kept", owner: owner, thread: "t-1", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewStore(newMemoryRecords())
			require.NoError(t, putAll(store, tt.puts))

			got := migrationhost.NewNames(store).Names(context.Background(), tt.owner, tt.thread)

			require.Equal(t, tt.want, got)
		})
	}
}

func TestHandoffNamesAreFalseWhenTheStoreFails(t *testing.T) {
	records := newMemoryRecords()
	records.failure = errors.New("store down")

	got := migrationhost.NewNames(migrationhost.NewStore(records)).Names(context.Background(), owner, "t-1")

	require.False(t, got)
}

const owner extension.ID = "git"

func setOp(
	key string,
	value string,
) witstorage.Op {
	return witstorage.OpSet{Value: witabi.Tuple3[string, []uint8, *uint64]{F0: key, F1: []byte(value)}}
}

func deleteOp(
	key string,
) witstorage.Op {
	return witstorage.OpDelete{Value: witabi.Tuple2[string, *uint64]{F0: key}}
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{entries: map[string]storageop.Entry{}, blobs: map[string][]byte{}}
}

func newStorage(
	memory *memoryStorage,
) witstorage.Host {
	return storagehost.New(owner, memory.ports())
}
