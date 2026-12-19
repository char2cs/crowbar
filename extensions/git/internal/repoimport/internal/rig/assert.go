package rig

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

func RequireRefusal(
	t Failer,
	err error,
	reason string,
) {
	t.Helper()
	var refused reject.RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("err = %v, want refusal %q", err, reason)
	}
	if refused.Reason != reason {
		t.Fatalf("reason = %q, want %q", refused.Reason, reason)
	}
}

func RequireGuestKind(
	t Failer,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}

type Failer interface {
	Helper()
	Fatalf(format string, args ...any)
}
