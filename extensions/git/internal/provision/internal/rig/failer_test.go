package rig_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

type probe struct {
	failed bool
}

func (p *probe) Helper() {}

func (p *probe) Fatalf(
	format string,
	args ...any,
) {
	p.failed = true
	_ = fmt.Sprintf(format, args...)
}

type failerCase struct {
	name       string
	check      func(p *probe)
	wantFailed bool
}

func (tc failerCase) run(t *testing.T) {
	p := &probe{}
	tc.check(p)
	if p.failed != tc.wantFailed {
		t.Fatalf("failed = %v", p.failed)
	}
}

func TestFailerHelpers(t *testing.T) {
	cases := []failerCase{
		{name: "folder decodes", check: func(p *probe) {
			if got := rig.FolderOf(p, answer.ActionResult{Value: `{"folder":"f1"}`}); got != "f1" {
				p.failed = true
			}
		}},
		{name: "folder rejects garbage", check: func(p *probe) { rig.FolderOf(p, answer.ActionResult{Value: "{"}) }, wantFailed: true},
		{name: "kind matches", check: func(p *probe) { rig.RequireKind(p, problem.Invalid("x"), problem.KindInvalid) }},
		{name: "kind mismatch", check: func(p *probe) { rig.RequireKind(p, problem.Invalid("x"), problem.KindNotFound) }, wantFailed: true},
		{name: "equal", check: func(p *probe) { rig.RequireEqual(p, 1, 1) }},
		{name: "unequal", check: func(p *probe) { rig.RequireEqual(p, 1, 2) }, wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
