package rig_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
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
		{name: "refusal matches", check: func(p *probe) { rig.RequireRefusal(p, reject.RefusedError{Reason: "why"}, "why") }},
		{name: "refusal reason differs", check: func(p *probe) { rig.RequireRefusal(p, reject.RefusedError{Reason: "why"}, "other") }, wantFailed: true},
		{name: "not a refusal", check: func(p *probe) { rig.RequireRefusal(p, problem.Invalid("x"), "why") }, wantFailed: true},
		{name: "kind matches", check: func(p *probe) { rig.RequireGuestKind(p, problem.Invalid("x"), problem.KindInvalid) }},
		{name: "kind differs", check: func(p *probe) { rig.RequireGuestKind(p, problem.Invalid("x"), problem.KindNotFound) }, wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
