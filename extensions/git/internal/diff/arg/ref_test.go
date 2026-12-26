package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
)

type checkRefCase struct {
	name    string
	ref     string
	wantErr bool
}

func (tc checkRefCase) run(t *testing.T) {
	err := arg.CheckRef(tc.ref)
	failed := (err != nil) != tc.wantErr || (err != nil && !errors.As(err, new(arg.InvalidError)))
	if failed {
		t.Fatalf("CheckRef(%q) = %v", tc.ref, err)
	}
}

func TestCheckRef(t *testing.T) {
	tests := []checkRefCase{
		{name: "branch", ref: "main"},
		{name: "empty", ref: "", wantErr: true},
		{name: "option lookalike", ref: "--output=x", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
