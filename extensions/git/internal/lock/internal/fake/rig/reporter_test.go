package rig_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
)

type probe struct {
	*testing.T
	failed bool
}

func (p *probe) Fatalf(
	format string,
	args ...any,
) {
	p.failed = true
}

type boom struct{}

func (boom) Error() string { return "boom" }

type reporterCase struct {
	name       string
	check      func(p *probe)
	wantFailed bool
}

func (tc reporterCase) run(t *testing.T) {
	p := &probe{T: t}
	tc.check(p)
	if p.failed != tc.wantFailed {
		t.Fatalf("failed = %v", p.failed)
	}
}

func TestRequireHelpersReportMismatches(t *testing.T) {
	cases := []reporterCase{
		{name: "no error passes", check: func(p *probe) { rig.RequireNoError(p, nil) }},
		{name: "error fails", check: func(p *probe) { rig.RequireNoError(p, errors.New("x")) }, wantFailed: true},
		{name: "equal passes", check: func(p *probe) { rig.RequireEqual(p, []int{1}, []int{1}) }},
		{name: "unequal fails", check: func(p *probe) { rig.RequireEqual(p, 1, 2) }, wantFailed: true},
		{name: "as passes", check: func(p *probe) { rig.RequireAs[boom](p, boom{}) }},
		{name: "as fails", check: func(p *probe) { rig.RequireAs[boom](p, errors.New("x")) }, wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
