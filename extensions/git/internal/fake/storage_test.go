package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func revision(value uint64) *uint64 {
	return &value
}

func seededStorage(
	t *testing.T,
	faults *fake.Faults,
) *fake.Storage {
	t.Helper()
	storage := fake.NewStorage(faults)
	_, err := storage.Set("k", []byte("old"), nil)
	requireNoError(t, err)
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
	storage := fake.NewStorage(fake.NewFaults())
	if c.seed {
		storage = seededStorage(t, fake.NewFaults())
	}
	got, err := storage.Set("k", []byte("new"), c.ifRevision)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.wantRevision)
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
	storage := seededStorage(t, fake.NewFaults())
	entry, found, err := storage.Get("k")
	requireNoError(t, err)
	requireEqual(t, found, true)
	entry.Value[0] = 'X'
	again, _, _ := storage.Get("k")
	requireEqual(t, string(again.Value), "old")
}

func TestStorageRaceWriteInjectsConflict(t *testing.T) {
	storage := seededStorage(t, fake.NewFaults())
	entry, _, err := storage.Get("k")
	requireNoError(t, err)
	storage.RaceWrite("k", []byte("competing"))
	_, err = storage.Set("k", []byte("mine"), revision(entry.Revision))
	requireConflict(t, err, 2)
	reread, _, err := storage.Get("k")
	requireNoError(t, err)
	requireEqual(t, string(reread.Value), "competing")
	_, err = storage.Set("k", []byte("merged"), revision(reread.Revision))
	requireNoError(t, err)
}

type deleteCase struct {
	name         string
	ifRevision   *uint64
	wantConflict uint64
	wantFound    bool
}

func (c deleteCase) run(t *testing.T) {
	storage := seededStorage(t, fake.NewFaults())
	err := storage.Delete("k", c.ifRevision)
	_, found, _ := storage.Get("k")
	requireEqual(t, found, c.wantFound)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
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
	ops          []fake.StorageOp
	wantConflict uint64
	wantKeys     []string
}

func (c batchCase) run(t *testing.T) {
	storage := seededStorage(t, fake.NewFaults())
	err := storage.Batch(c.ops)
	keys, _ := storage.List("")
	requireEqual(t, keys, c.wantKeys)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
}

func TestStorageBatch(t *testing.T) {
	cases := []batchCase{
		{
			name:     "all operations apply together",
			ops:      []fake.StorageOp{fake.SetOp("b", []byte("2"), nil), fake.DeleteOp("k", nil)},
			wantKeys: []string{"b"},
		},
		{
			name:         "one conflicting operation applies nothing",
			ops:          []fake.StorageOp{fake.SetOp("b", []byte("2"), nil), fake.SetOp("k", []byte("x"), revision(9))},
			wantConflict: 1,
			wantKeys:     []string{"k"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStorageListFiltersByPrefixInOrder(t *testing.T) {
	storage := fake.NewStorage(fake.NewFaults())
	for _, key := range []string{"review/b", "viewed/a", "review/a"} {
		_, err := storage.Set(key, nil, nil)
		requireNoError(t, err)
	}
	keys, err := storage.List("review/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"review/a", "review/b"})
}

func TestStorageBlobs(t *testing.T) {
	storage := fake.NewStorage(fake.NewFaults())
	requireNoError(t, storage.BlobPut("logo/a", []byte("png")))
	data, found, err := storage.BlobGet("logo/a")
	requireNoError(t, err)
	requireEqual(t, string(data), "png")
	requireEqual(t, found, true)
	keys, err := storage.BlobList("logo/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"logo/a"})
	requireNoError(t, storage.BlobDelete("logo/a"))
	_, found, _ = storage.BlobGet("logo/a")
	requireEqual(t, found, false)
}

func TestStorageInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	storage := fake.NewStorage(faults)
	faults.Inject(fake.CallStorageGet, fake.NewError(fake.KindUnavailable, "down"), 1)
	_, _, err := storage.Get("k")
	requireKind(t, err, fake.KindUnavailable)
	_, _, err = storage.Get("k")
	requireNoError(t, err)
}
