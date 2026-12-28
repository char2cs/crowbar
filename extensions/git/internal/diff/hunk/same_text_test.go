package hunk_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

type sameTextCase struct {
	name    string
	chunks  []string
	want    bool
	stopped bool
}

func (tc sameTextCase) run(t *testing.T) {
	same := hunk.NewSameText("abcd")
	var err error
	for _, chunk := range tc.chunks {
		_, err = same.Write([]byte(chunk))
	}
	if same.Same() != tc.want || errors.Is(err, output.ErrEnough) != tc.stopped {
		t.Fatalf("Same = %v, err = %v", same.Same(), err)
	}
}

func TestSameText(t *testing.T) {
	cases := []sameTextCase{
		{name: "equal in pieces", chunks: []string{"ab", "cd"}, want: true},
		{name: "shorter", chunks: []string{"ab"}},
		{name: "longer", chunks: []string{"abcd", "e"}, stopped: true},
		{name: "different", chunks: []string{"abXd"}, stopped: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
