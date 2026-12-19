package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
)

func revision(value uint64) *uint64 {
	return &value
}

func seededStorage(
	t *testing.T,
	faults *fault.Faults,
) *storage.Storage {
	t.Helper()
	storage := storage.NewStorage(faults)
	_, err := storage.Set("k", []byte("old"), nil)
	expect.NoError(t, err)
	return storage
}

type setCase struct {
	name         string
	seed         bool
	ifRevision   *uint64
	wantRevision uint64
	wantConflict uint64
}

func (c setCase) run(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	if c.seed {
		storage = seededStorage(t, fault.NewFaults())
	}
	got, err := storage.Set("k", []byte("new"), c.ifRevision)
	if c.wantConflict != 0 {
		expect.Conflict(t, err, c.wantConflict)
		return
	}
	expect.NoError(t, err)
	expect.Equal(t, got, c.wantRevision)
}

func TestStorageSet(t *testing.T) {
	cases := []setCase{
		{name: "create without condition", wantRevision: 1},
		{name: "create requiring absence", ifRevision: revision(0), wantRevision: 1},
		{name: "update at current revision", seed: true, ifRevision: revision(1), wantRevision: 2},
		{name: "update unconditionally", seed: true, wantRevision: 2},
		{name: "stale revision conflicts with the current one", seed: true, ifRevision: revision(5), wantConflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStorageGetReturnsACopy(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	entry, found, err := storage.Get("k")
	expect.NoError(t, err)
	expect.Equal(t, found, true)
	entry.Value[0] = 'X'
	again, _, _ := storage.Get("k")
	expect.Equal(t, string(again.Value), "old")
}

func TestStorageRaceWriteInjectsConflict(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	entry, _, err := storage.Get("k")
	expect.NoError(t, err)
	storage.RaceWrite("k", []byte("competing"))
	_, err = storage.Set("k", []byte("mine"), revision(entry.Revision))
	expect.Conflict(t, err, 2)
	reread, _, err := storage.Get("k")
	expect.NoError(t, err)
	expect.Equal(t, string(reread.Value), "competing")
	_, err = storage.Set("k", []byte("merged"), revision(reread.Revision))
	expect.NoError(t, err)
}

type deleteCase struct {
	name         string
	ifRevision   *uint64
	wantConflict uint64
	wantFound    bool
}

func (c deleteCase) run(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	err := storage.Delete("k", c.ifRevision)
	_, found, _ := storage.Get("k")
	expect.Equal(t, found, c.wantFound)
	if c.wantConflict != 0 {
		expect.Conflict(t, err, c.wantConflict)
		return
	}
	expect.NoError(t, err)
}

func TestStorageDelete(t *testing.T) {
	cases := []deleteCase{
		{name: "unconditional delete"},
		{name: "delete at current revision", ifRevision: revision(1)},
		{name: "stale delete conflicts and keeps the entry", ifRevision: revision(9), wantConflict: 1, wantFound: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type batchCase struct {
	name         string
	ops          []storage.StorageOp
	wantConflict uint64
	wantKeys     []string
}

func (c batchCase) run(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	err := storage.Batch(c.ops)
	keys, _ := storage.List("")
	expect.Equal(t, keys, c.wantKeys)
	if c.wantConflict != 0 {
		expect.Conflict(t, err, c.wantConflict)
		return
	}
	expect.NoError(t, err)
}

func TestStorageBatch(t *testing.T) {
	cases := []batchCase{
		{
			name:     "all operations apply together",
			ops:      []storage.StorageOp{storage.SetOp("b", []byte("2"), nil), storage.DeleteOp("k", nil)},
			wantKeys: []string{"b"},
		},
		{
			name:         "one conflicting operation applies nothing",
			ops:          []storage.StorageOp{storage.SetOp("b", []byte("2"), nil), storage.SetOp("k", []byte("x"), revision(9))},
			wantConflict: 1,
			wantKeys:     []string{"k"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStorageListFiltersByPrefixInOrder(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	for _, key := range []string{"review/b", "viewed/a", "review/a"} {
		_, err := storage.Set(key, nil, nil)
		expect.NoError(t, err)
	}
	keys, err := storage.List("review/")
	expect.NoError(t, err)
	expect.Equal(t, keys, []string{"review/a", "review/b"})
}

func TestStorageBlobs(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	expect.NoError(t, storage.BlobPut("logo/a", []byte("png")))
	data, found, err := storage.BlobGet("logo/a")
	expect.NoError(t, err)
	expect.Equal(t, string(data), "png")
	expect.Equal(t, found, true)
	keys, err := storage.BlobList("logo/")
	expect.NoError(t, err)
	expect.Equal(t, keys, []string{"logo/a"})
	expect.NoError(t, storage.BlobDelete("logo/a"))
	_, found, _ = storage.BlobGet("logo/a")
	expect.Equal(t, found, false)
}

func TestStorageInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	storage := storage.NewStorage(faults)
	faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 1)
	_, _, err := storage.Get("k")
	expect.Kind(t, err, fault.KindUnavailable)
	_, _, err = storage.Get("k")
	expect.NoError(t, err)
}
