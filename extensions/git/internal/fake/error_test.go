package fake_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func asFake(
	t *testing.T,
	err error,
) (failure fake.Error) {
	t.Helper()
	if !errors.As(err, &failure) {
		t.Fatalf("error %v is not a fake.Error", err)
	}
	return failure
}

func requireKind(
	t *testing.T,
	err error,
	kind fake.ErrorKind,
) {
	t.Helper()
	requireEqual(t, asFake(t, err).Kind, kind)
}

func requireConflict(
	t *testing.T,
	err error,
	revision uint64,
) {
	t.Helper()
	failure := asFake(t, err)
	requireEqual(t, failure.Kind, fake.KindConflict)
	requireEqual(t, failure.Revision, revision)
}

func TestError(t *testing.T) {
	cases := []struct {
		name         string
		failure      fake.Error
		wantText     string
		wantKind     fake.ErrorKind
		wantRevision uint64
	}{
		{
			name:     "new error carries kind and message",
			failure:  fake.NewError(fake.KindNotFound, "no thread"),
			wantText: "not-found: no thread",
			wantKind: fake.KindNotFound,
		},
		{
			name:         "conflict carries the current revision",
			failure:      fake.Conflict(7),
			wantText:     "conflict: revision 7",
			wantKind:     fake.KindConflict,
			wantRevision: 7,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := asFake(t, tc.failure)
			requireEqual(t, got.Kind, tc.wantKind)
			requireEqual(t, got.Revision, tc.wantRevision)
			requireEqual(t, got.Error(), tc.wantText)
		})
	}
}
