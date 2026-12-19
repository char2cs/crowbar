package fake

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

const saveFormat = `{"kind":"integrate","folders":[%s]}`

type Reporter interface {
	Helper()
	Fatalf(
		format string,
		args ...any,
	)
}

func RequireFinished(
	t Reporter,
	w *World,
	note string,
) {
	operation := w.Operation()
	if operation.Failed() {
		t.Fatalf("operation failed: %+v", operation)
	}
	if !operation.Succeeded() {
		t.Fatalf("operation did not succeed: %+v", operation)
	}
	if operation.Note() != note {
		t.Fatalf("note = %q, want %q", operation.Note(), note)
	}
}

func Saved(keys ...string) string {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		quoted = append(quoted, `"`+key+`"`)
	}
	return fmt.Sprintf(saveFormat, strings.Join(quoted, ","))
}

func RefusedWith(
	err error,
	reason string,
) bool {
	var refused refuse.RefusedError
	if !errors.As(err, &refused) {
		return false
	}
	return refused.Reason == reason
}

func IsBusy(err error) bool {
	var busy refuse.BusyError
	return errors.As(err, &busy)
}

func RequireKind(
	t Reporter,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}
