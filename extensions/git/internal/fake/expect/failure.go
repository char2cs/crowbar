package expect

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

func Failure(
	t *testing.T,
	err error,
) (failure fault.Error) {
	t.Helper()
	if !errors.As(err, &failure) {
		t.Fatalf("error %v is not a fake.Error", err)
	}
	return failure
}

func Kind(
	t *testing.T,
	err error,
	kind fault.ErrorKind,
) {
	t.Helper()
	Equal(t, Failure(t, err).Kind, kind)
}

func Conflict(
	t *testing.T,
	err error,
	revision uint64,
) {
	t.Helper()
	failure := Failure(t, err)
	Equal(t, failure.Kind, fault.KindConflict)
	Equal(t, failure.Revision, revision)
}
