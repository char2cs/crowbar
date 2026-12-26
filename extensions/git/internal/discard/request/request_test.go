package request_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
)

type requestDropKeyCase struct {
	name string
	in   request.Request
	want string
}

func (tc requestDropKeyCase) run(t *testing.T) {
	if got := tc.in.DropKey(); got != tc.want {
		t.Fatalf("DropKey = %q, want %q", got, tc.want)
	}
}

func TestRequestDropKey(t *testing.T) {
	tests := []requestDropKeyCase{
		{name: "dropping", in: request.Request{Key: "k", DropBranch: true}, want: "k"},
		{name: "keeping", in: request.Request{Key: "k"}, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type requestUncheckedCase struct {
	name string
	in   request.Request
	want bool
}

func (tc requestUncheckedCase) run(t *testing.T) {
	if got := tc.in.Unchecked(); got != tc.want {
		t.Fatalf("Unchecked = %v, want %v", got, tc.want)
	}
}

func TestRequestUnchecked(t *testing.T) {
	tests := []requestUncheckedCase{
		{name: "fresh", in: request.Request{}, want: false},
		{name: "keep consent", in: request.Request{Consent: request.ConsentKeep}, want: false},
		{name: "discard consent", in: request.Request{Consent: request.ConsentDiscard}, want: true},
		{name: "checked retry", in: request.Request{RetryState: request.CheckedJSON}, want: true},
		{name: "unchecked retry", in: request.Request{RetryState: `{"kind":"discard","checked":false}`}, want: false},
		{name: "other retry kind", in: request.Request{RetryState: `{"kind":"x","checked":true}`}, want: false},
		{name: "malformed retry", in: request.Request{RetryState: `{`}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
