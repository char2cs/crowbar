package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type baseRefs struct {
	ref string
	err error
}

func (b baseRefs) Base(invocation.Call) (
	string,
	error,
) {
	return b.ref, b.err
}

type resolveCase struct {
	name    string
	refs    baseRefs
	commit  string
	want    string
	wantErr error
}

func (tc resolveCase) run(t *testing.T) {
	got, err := arg.Resolve(tc.refs, invocation.Call{}, tc.commit)
	if !errors.Is(err, tc.wantErr) || got != tc.want {
		t.Fatalf("Resolve = %q, %v", got, err)
	}
}

func TestResolve(t *testing.T) {
	failure := errors.New("no base")
	tests := []resolveCase{
		{name: "a commit is diffed against its parent", commit: "abc", want: "abc^..abc"},
		{name: "no commit uses the base", refs: baseRefs{ref: "main..HEAD"}, want: "main..HEAD"},
		{name: "base failure", refs: baseRefs{err: failure}, wantErr: failure},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
	if _, err := arg.Resolve(baseRefs{}, invocation.Call{}, "-x"); !errors.As(err, new(arg.InvalidError)) {
		t.Fatalf("option commit error = %v", err)
	}
}
