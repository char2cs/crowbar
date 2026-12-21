package assert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/assert"
)

type probe struct {
	failed bool
}

func (p *probe) Helper() {}

func (p *probe) Fatalf(
	_ string,
	_ ...any,
) {
	p.failed = true
}

type equalCase struct {
	name       string
	got        string
	want       string
	wantFailed bool
}

func (tc equalCase) run(t *testing.T) {
	p := &probe{}
	assert.RequireEqual(p, tc.got, tc.want)
	if p.failed != tc.wantFailed {
		t.Fatalf("failed = %v", p.failed)
	}
}

func TestRequireEqualFailsOnlyOnAMismatch(t *testing.T) {
	cases := []equalCase{
		{name: "same", got: "a", want: "a"},
		{name: "different", got: "a", want: "b", wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
