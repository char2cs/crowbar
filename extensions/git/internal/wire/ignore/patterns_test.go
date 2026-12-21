package ignore_test

import (
	"errors"
	"reflect"
	"testing"

	fault "github.com/char2cs/crowbar/extensions/git/internal/ignore/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
)

func TestPatternsPushToTheFolder(t *testing.T) {
	source := &folders{}
	if err := wire.NewPatterns(source).SetIgnorePatterns("space", "k", []string{"a"}); err != nil {
		t.Fatalf("push: %v", err)
	}
	want := []patternPush{{space: "space", key: "k", patterns: []string{"a"}}}
	if !reflect.DeepEqual(source.pushed, want) {
		t.Fatalf("pushed = %+v, want %+v", source.pushed, want)
	}
}

type refusalCase struct {
	name    string
	failure error
	refused bool
}

func (tc refusalCase) run(t *testing.T) {
	err := wire.NewPatterns(&folders{failure: tc.failure}).SetIgnorePatterns("space", "k", nil)
	var refusal fault.RefusedError
	if err == nil || errors.As(err, &refusal) != tc.refused {
		t.Fatalf("err = %v, refused want %v", err, tc.refused)
	}
	if tc.refused && refusal.Reason != "no" {
		t.Fatalf("reason = %q", refusal.Reason)
	}
}

func TestPatternsMapDenialsToRefusals(t *testing.T) {
	cases := []refusalCase{
		{"refused", problem.Error{Kind: problem.KindRefused, Message: "no"}, true},
		{"needs approval", problem.Error{Kind: problem.KindNeedsApproval, Message: "no"}, true},
		{"failed", problem.Error{Kind: problem.KindFailed, Message: "no"}, false},
		{"plain", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
