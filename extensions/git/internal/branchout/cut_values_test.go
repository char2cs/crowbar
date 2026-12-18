package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestCutNeedsWellFormedValues(t *testing.T) {
	tests := []string{`{`, `{}`, ``, `{"branch":""}`}
	for _, values := range tests {
		t.Run(values, func(t *testing.T) {
			r := newRig(t)
			r.queue()
			_, err := r.service.Cut(r.call(), values)
			requireKind(t, err, problem.KindInvalid)
			requireEqual(t, len(r.host.Operations.Started()), 0)
		})
	}
}

func TestRetryNeedsWellFormedValues(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Retry(r.call(), `{`)
	requireKind(t, err, problem.KindInvalid)
	r.requireNothingQueued()
}

func TestRetryGeneratesANameWhenTheNoticeCarriedNone(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.Retry(r.call(), ``); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireQueued("chat-aaaa1111")
}

func TestCutValuesCodec(t *testing.T) {
	encoded, err := branchout.EncodeCutValues("feat")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	requireEqual(t, encoded, `{"branch":"feat"}`)
	branch, err := branchout.DecodeCutValues(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, branch, "feat")
	_, err = branchout.DecodeCutValues(`{"branch":3}`)
	requireKind(t, err, problem.KindInvalid)
}
