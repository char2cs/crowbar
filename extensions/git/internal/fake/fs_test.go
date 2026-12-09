package fake_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func newFs() (
	*fake.Fs,
	*fake.Clock,
) {
	clock := fake.NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return fake.NewFs(fake.NewFaults(), clock), clock
}

func TestFsReadWindow(t *testing.T) {
	cases := []struct {
		name   string
		offset uint64
		length uint32
		want   string
	}{
		{name: "whole file", length: 100, want: "hello world"},
		{name: "prefix", length: 5, want: "hello"},
		{name: "middle", offset: 6, length: 3, want: "wor"},
		{name: "past the end", offset: 50, length: 5, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs, _ := newFs()
			requireNoError(t, fs.Write("/w/a.txt", []byte("hello world")))
			got, err := fs.Read("/w/a.txt", tc.offset, tc.length)
			requireNoError(t, err)
			requireEqual(t, string(got), tc.want)
		})
	}
}

func TestFsMissingPathsAreNotFound(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Mkdir("/w"))
	_, readMissing := fs.Read("/w/none", 0, 1)
	_, readDir := fs.Read("/w", 0, 1)
	_, list := fs.List("/none")
	_, stat := fs.Stat("/none")
	cases := map[string]error{
		"read":             readMissing,
		"read a directory": readDir,
		"list":             list,
		"stat":             stat,
		"remove":           fs.Remove("/none", fake.DepthTree),
		"rename":           fs.Rename("/none", "/other"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			requireKind(t, err, fake.KindNotFound)
		})
	}
}

func TestFsListAndStat(t *testing.T) {
	fs, clock := newFs()
	requireNoError(t, fs.Write("/w/.git/index.lock", nil))
	clock.Advance(11 * time.Second)
	requireNoError(t, fs.Write("/w/b.txt", []byte("bb")))
	listed, err := fs.List("/w")
	requireNoError(t, err)
	var names []string
	for _, entry := range listed {
		names = append(names, entry.Name)
	}
	requireEqual(t, names, []string{".git", "b.txt"})
	lock, _ := fs.Stat("/w/.git/index.lock")
	file, _ := fs.Stat("/w/b.txt")
	dir, _ := fs.Stat("/w/.git")
	requireEqual(t, file.Size, uint64(2))
	requireEqual(t, file.Dir, false)
	requireEqual(t, dir.Dir, true)
	requireEqual(t, file.ModifiedMs-lock.ModifiedMs, uint64(11000))
}

type removeCase struct {
	name     string
	path     string
	depth    fake.Depth
	wantKind fake.ErrorKind
	wantGone []string
	wantKept []string
}

func (c removeCase) run(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Write("/w/a.txt", []byte("a")))
	requireNoError(t, fs.Write("/w/d/x", []byte("x")))
	err := fs.Remove(c.path, c.depth)
	for _, gone := range c.wantGone {
		_, statErr := fs.Stat(gone)
		requireKind(t, statErr, fake.KindNotFound)
	}
	for _, kept := range c.wantKept {
		_, statErr := fs.Stat(kept)
		requireNoError(t, statErr)
	}
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
}

func TestFsRemove(t *testing.T) {
	cases := []removeCase{
		{name: "a file", path: "/w/a.txt", depth: fake.DepthSingle, wantGone: []string{"/w/a.txt"}, wantKept: []string{"/w/d/x"}},
		{name: "a non-empty directory at single depth fails", path: "/w/d", depth: fake.DepthSingle, wantKind: fake.KindFailed, wantKept: []string{"/w/d", "/w/d/x"}},
		{name: "a directory tree", path: "/w/d", depth: fake.DepthTree, wantGone: []string{"/w/d", "/w/d/x"}, wantKept: []string{"/w/a.txt"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFsRenameMovesSubtrees(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Write("/w/old/f", []byte("data")))
	requireNoError(t, fs.Rename("/w/old", "/w/new"))
	moved, err := fs.Read("/w/new/f", 0, 10)
	requireNoError(t, err)
	requireEqual(t, string(moved), "data")
	_, oldErr := fs.Stat("/w/old")
	requireKind(t, oldErr, fake.KindNotFound)
}

func TestFsInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	fs := fake.NewFs(faults, fake.NewClock(time.Time{}))
	faults.Inject(fake.CallFsWrite, fake.NewError(fake.KindDeniedNeedsApproval, "fs:read-write"), 1)
	requireKind(t, fs.Write("/w/a", nil), fake.KindDeniedNeedsApproval)
	_, err := fs.Stat("/w/a")
	requireKind(t, err, fake.KindNotFound)
}
