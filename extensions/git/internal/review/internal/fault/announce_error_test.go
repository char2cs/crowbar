package fault_test

import (
	"errors"
	"strings"
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

func TestAnnounceErrorWrapsTheHostFailure(t *testing.T) {
	r := newRig(t)
	boom := domainfault.NewError(domainfault.KindFailed, "boom")
	r.host.Faults.Inject(domainfault.CallEventsEmit, boom, 1)
	err := errOnly(r.service.Post(ownerOne, lineComment("hi")))
	requireKind[fault.AnnounceError](t, err)
	requireContains(t, err, "review: announce")
	requireEqual(t, errors.Is(err, boom), true)
}

func errOnly[T any](
	_ T,
	err error,
) error {
	return err
}

func requireKind[T error](
	t *testing.T,
	err error,
) {
	t.Helper()
	_ = requireAs[T](t, err)
}

func requireContains(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want it to contain %q", text)
	}
	if !strings.Contains(err.Error(), text) {
		t.Fatalf("err = %v, want it to contain %q", err, text)
	}
}
