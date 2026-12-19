package rig

import (
	"errors"
	"reflect"
)

type Reporter interface {
	Helper()
	TempDir() string
	Fatalf(
		format string,
		args ...any,
	)
}

func RequireNoError(
	t Reporter,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func RequireEqual[T any](
	t Reporter,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func RequireAs[T error](
	t Reporter,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error %v is not %T", err, target)
	}
	return target
}
