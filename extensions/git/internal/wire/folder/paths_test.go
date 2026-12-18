package folder_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

type stats struct {
	failure error
}

func (s stats) Stat(path string) (
	entry cli.Entry,
	err error,
) {
	return cli.Entry{}, s.failure
}

type existsCase struct {
	name    string
	failure error
	exists  bool
	want    error
}

func (tc existsCase) run(t *testing.T) {
	exists, err := wire.NewPaths(stats{failure: tc.failure}).Exists("/w")
	if exists != tc.exists || !errors.Is(err, tc.want) {
		t.Fatalf("exists = %v err = %v, want %v %v", exists, err, tc.exists, tc.want)
	}
}

func TestPathsExistsClassifiesTheStat(t *testing.T) {
	boom := errors.New("boom")
	cases := []existsCase{
		{"present", nil, true, nil},
		{"missing", denied(problem.KindNotFound), false, nil},
		{"denied", denied(problem.KindNeedsApproval), false, folder.DeniedError{Op: "fs"}},
		{"other", boom, false, boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
