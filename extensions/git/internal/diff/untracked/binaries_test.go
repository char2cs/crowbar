package untracked_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

type binariesCase struct {
	name string
	list reply
	want []scan.FileOutline
	fail string
}

func (tc binariesCase) run(t *testing.T) {
	files, err := untracked.Binaries(scriptedGit{list: tc.list}, "/r")
	if !reflect.DeepEqual(files, tc.want) {
		t.Fatalf("files = %+v, want %+v", files, tc.want)
	}
	requireFailure(t, err, tc.fail)
}

func TestBinaries(t *testing.T) {
	listed := "i/      w/lf    attr/                 \tnew.txt\x00" +
		"i/      w/-text attr/                 \tdir/a b.png\x00" +
		"i/      w/none  attr/                 \tempty\x00"
	cases := []binariesCase{
		{name: "only binary content", list: out(listed), want: []scan.FileOutline{{Path: "dir/a b.png", Hunks: []scan.HunkShape{}, IsBinary: true}}},
		{name: "no new files"},
		{name: "git does not start", list: reply{err: errors.New("spawn")}, fail: "spawn"},
		{name: "git cannot list", list: exit(128, "", "fatal: list"), fail: "fatal: list"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
