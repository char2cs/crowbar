package pending_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/pending"
)

const notARepository = 128

type shell struct {
	exit    int
	failure error
}

func (s shell) Run(
	_ string,
	_ ...string,
) (
	result cli.Result,
	err error,
) {
	return cli.Result{ExitCode: s.exit}, s.failure
}

type counted struct {
	failure error
}

func (c counted) Work(string) (
	work porcelain.Work,
	err error,
) {
	return porcelain.Work{Uncommitted: 2}, c.failure
}

type countCase struct {
	name    string
	dir     string
	git     shell
	status  counted
	want    int
	wantErr bool
}

func (tc countCase) run(t *testing.T) {
	got, err := pending.New(tc.git, tc.status).Count(tc.dir)
	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("Count = %d, %v; want %d", got, err, tc.want)
	}
}

func TestCount(t *testing.T) {
	broken := errors.New("broken")
	tests := []countCase{
		{name: "no folder"},
		{name: "a folder outside git", dir: "/notes", git: shell{exit: notARepository}},
		{name: "a checkout", dir: "/work", want: 2},
		{name: "git cannot run", dir: "/work", git: shell{failure: broken}, wantErr: true},
		{name: "the status cannot be read", dir: "/work", status: counted{failure: broken}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
