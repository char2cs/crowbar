package migration_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
)

type records struct {
	mu    sync.Mutex
	items map[string]migrationhost.MigrationRecord
}

func (r *records) FindByKey(
	_ context.Context,
	id string,
) (
	*migrationhost.MigrationRecord,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, found := r.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (r *records) Save(
	_ context.Context,
	item migrationhost.MigrationRecord,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[item.Extension] = item
	return nil
}

func (r *records) Delete(
	_ context.Context,
	id string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

type handoffCase struct {
	name string
	puts [][2]string
	want map[string][]byte
}

func TestHandoff_PutKeepsEntriesPerOwner(t *testing.T) {
	tests := []handoffCase{
		{"one key", [][2]string{{"locks/", "a"}}, map[string][]byte{"locks/": []byte("a")}},
		{
			"several keys",
			[][2]string{{"locks/", "a"}, {"review/", "b"}, {"move/t-1", "c"}},
			map[string][]byte{"locks/": []byte("a"), "review/": []byte("b"), "move/t-1": []byte("c")},
		},
		{"latest value wins", [][2]string{{"k", "one"}, {"k", "two"}}, map[string][]byte{"k": []byte("two")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c handoffCase) check(t *testing.T) {
	held := &records{items: map[string]migrationhost.MigrationRecord{}}
	handoff := migration.NewHandoff(held, extension.ID("git"))
	for _, put := range c.puts {
		require.NoError(t, handoff.Put(context.Background(), put[0], []byte(put[1])))
	}

	record, err := held.FindByKey(context.Background(), "git")

	require.NoError(t, err)
	require.NotNil(t, record)
	var kept map[string][]byte
	require.NoError(t, json.Unmarshal(record.Entries, &kept))
	require.Equal(t, c.want, kept)
}
