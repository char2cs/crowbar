package check_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
)

var errBoom = errors.New("boom")

type sameCase struct {
	name string
	got  error
	want error
	same bool
}

func (tc sameCase) run(t *testing.T) {
	if got := check.SameError(tc.got, tc.want); got != tc.same {
		t.Fatalf("SameError = %v, want %v", got, tc.same)
	}
}

func TestSameError(t *testing.T) {
	cases := []sameCase{
		{name: "both nil", same: true},
		{name: "unexpected error", got: errBoom},
		{name: "missing error", want: errBoom},
		{name: "wrapped match", got: fmt.Errorf("ctx: %w", errBoom), want: errBoom, same: true},
		{name: "different", got: errors.New("x"), want: errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
