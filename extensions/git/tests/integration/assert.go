package integration

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

const saveFormat = `{"kind":"integrate","folders":[%s]}`

func RequireFinished(
	t assertion.Reporter,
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
	var refused refuse.Error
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
	t assertion.Reporter,
	err error,
	variety problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != variety {
		t.Fatalf("err = %v, want kind %q", err, variety)
	}
}

func Invoke(
	t assertion.Reporter,
	w *World,
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	routes, _ := w.Service().Actions()
	route, found := routes[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	return route(call, values)
}
