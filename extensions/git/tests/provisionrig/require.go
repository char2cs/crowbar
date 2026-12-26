package provisionrig

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

const (
	spaceID    = "space-1"
	ThreadID   = "thread-1"
	MainBranch = "main"
)

func FolderOf(
	t assertion.Reporter,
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
	t assertion.Reporter,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	var guestErr problem.Error
	if !errors.As(err, &guestErr) || guestErr.Kind != kind {
		t.Fatalf("err = %v, want kind %s", err, kind)
	}
}
