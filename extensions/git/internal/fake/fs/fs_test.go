package fs_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
)

func newFs() (
	*fakefs.Fs,
	*clock.Clock,
) {
	timeSource := clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return fakefs.NewFs(fault.NewFaults(), timeSource), timeSource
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
			expect.NoError(t, fs.Write("/w/a.txt", []byte("hello world")))
			got, err := fs.Read("/w/a.txt", tc.offset, tc.length)
			expect.NoError(t, err)
			expect.Equal(t, string(got), tc.want)
		})
	}
}

func TestFsMissingPathsAreNotFound(t *testing.T) {
	fs, _ := newFs()
	expect.NoError(t, fs.Mkdir("/w"))
	_, readMissing := fs.Read("/w/none", 0, 1)
	_, readDir := fs.Read("/w", 0, 1)
	_, list := fs.List("/none")
	_, stat := fs.Stat("/none")
	cases := map[string]error{
		"read":             readMissing,
		"read a directory": readDir,
		"list":             list,
		"stat":             stat,
		"remove":           fs.Remove("/none", fakefs.DepthTree),
		"rename":           fs.Rename("/none", "/other"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			expect.Kind(t, err, fault.KindNotFound)
		})
	}
}

func TestFsListAndStat(t *testing.T) {
	fs, timeSource := newFs()
	expect.NoError(t, fs.Write("/w/.git/index.lock", nil))
	timeSource.Advance(11 * time.Second)
	expect.NoError(t, fs.Write("/w/b.txt", []byte("bb")))
	listed, err := fs.List("/w")
	expect.NoError(t, err)
	var names []string
	for _, entry := range listed {
		names = append(names, entry.Name)
	}
	expect.Equal(t, names, []string{".git", "b.txt"})
	lock, _ := fs.Stat("/w/.git/index.lock")
	file, _ := fs.Stat("/w/b.txt")
	dir, _ := fs.Stat("/w/.git")
	expect.Equal(t, file.Size, uint64(2))
	expect.Equal(t, file.Dir, false)
	expect.Equal(t, dir.Dir, true)
	expect.Equal(t, file.ModifiedMs-lock.ModifiedMs, uint64(11000))
}

type removeCase struct {
	name     string
	path     string
	depth    fakefs.Depth
	wantKind fault.ErrorKind
	wantGone []string
	wantKept []string
}

func (c removeCase) run(t *testing.T) {
	fs, _ := newFs()
	expect.NoError(t, fs.Write("/w/a.txt", []byte("a")))
	expect.NoError(t, fs.Write("/w/d/x", []byte("x")))
	err := fs.Remove(c.path, c.depth)
	for _, gone := range c.wantGone {
		_, statErr := fs.Stat(gone)
		expect.Kind(t, statErr, fault.KindNotFound)
	}
	for _, kept := range c.wantKept {
		_, statErr := fs.Stat(kept)
		expect.NoError(t, statErr)
	}
	if c.wantKind != "" {
		expect.Kind(t, err, c.wantKind)
		return
	}
	expect.NoError(t, err)
}

func TestFsRemove(t *testing.T) {
	cases := []removeCase{
		{name: "a file", path: "/w/a.txt", depth: fakefs.DepthSingle, wantGone: []string{"/w/a.txt"}, wantKept: []string{"/w/d/x"}},
		{name: "a non-empty directory at single depth fails", path: "/w/d", depth: fakefs.DepthSingle, wantKind: fault.KindFailed, wantKept: []string{"/w/d", "/w/d/x"}},
		{name: "a directory tree", path: "/w/d", depth: fakefs.DepthTree, wantGone: []string{"/w/d", "/w/d/x"}, wantKept: []string{"/w/a.txt"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFsRenameMovesSubtrees(t *testing.T) {
	fs, _ := newFs()
	expect.NoError(t, fs.Write("/w/old/f", []byte("data")))
	expect.NoError(t, fs.Rename("/w/old", "/w/new"))
	moved, err := fs.Read("/w/new/f", 0, 10)
	expect.NoError(t, err)
	expect.Equal(t, string(moved), "data")
	_, oldErr := fs.Stat("/w/old")
	expect.Kind(t, oldErr, fault.KindNotFound)
}

func TestFsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	fs := fakefs.NewFs(faults, clock.New(time.Time{}))
	faults.Inject(fault.CallFsWrite, fault.NewError(fault.KindDeniedNeedsApproval, "fs:read-write"), 1)
	expect.Kind(t, fs.Write("/w/a", nil), fault.KindDeniedNeedsApproval)
	_, err := fs.Stat("/w/a")
	expect.Kind(t, err, fault.KindNotFound)
}
