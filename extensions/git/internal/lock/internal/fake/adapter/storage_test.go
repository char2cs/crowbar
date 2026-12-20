package adapter_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type storageCase struct {
	name         string
	first        uint64
	second       uint64
	wantConflict bool
}

func (tc storageCase) run(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	store := adapter.NewStorage(host.Storage)
	if err := store.Set("k", []byte("one"), tc.first); err != nil {
		t.Fatal(err)
	}
	err := store.Set("k", []byte("two"), tc.second)
	var conflict veto.ConflictError
	if errors.As(err, &conflict) != tc.wantConflict {
		t.Fatalf("err = %v", err)
	}
	entry, found, err := store.Get("k")
	failed := err != nil || !found || len(entry.Value) == 0
	if failed {
		t.Fatalf("entry = %+v, found = %v, err = %v", entry, found, err)
	}
}

func TestStorageTranslatesRevisionConflicts(t *testing.T) {
	cases := []storageCase{
		{name: "fresh revision", first: 0, second: 1},
		{name: "stale revision", first: 0, second: 7, wantConflict: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
