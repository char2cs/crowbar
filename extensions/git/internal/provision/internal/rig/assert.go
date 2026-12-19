package rig

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func FolderOf(
	t Failer,
	result answer.ActionResult,
) string {
	t.Helper()
	var value struct {
		Folder string `json:"folder"`
	}
	if err := codec.DecodeJSON([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode result %q: %v", result.Value, err)
	}
	return value.Folder
}

func RequireKind(
	t Failer,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	var guestErr problem.Error
	if !errors.As(err, &guestErr) || guestErr.Kind != kind {
		t.Fatalf("err = %v, want kind %s", err, kind)
	}
}

func RequireEqual[T comparable](
	t Failer,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

type Failer interface {
	Helper()
	Fatalf(format string, args ...any)
}
