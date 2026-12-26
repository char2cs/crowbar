package file_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/file"
)

type stats struct {
	failure error
}

func (s stats) Stat(path string) (
	entry port.Entry,
	err error,
) {
	return port.Entry{}, s.failure
}

type existsCase struct {
	name    string
	failure error
	exists  bool
	want    error
}

func (tc existsCase) run(t *testing.T) {
	exists, err := file.NewPaths(stats{failure: tc.failure}).Exists("/w")
	if exists != tc.exists || !errors.Is(err, tc.want) {
		t.Fatalf("exists = %v err = %v, want %v %v", exists, err, tc.exists, tc.want)
	}
}

func TestPathsExistsClassifiesTheStat(t *testing.T) {
	boom := errors.New("boom")
	cases := []existsCase{
		{"present", nil, true, nil},
		{"missing", denied(problem.KindNotFound), false, nil},
		{"denied", denied(problem.KindNeedsApproval), false, failure.DeniedError{Op: "fs"}},
		{"other", boom, false, boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func denied(kind problem.ErrorKind) error {
	return problem.Error{Kind: kind, Message: "no"}
}
