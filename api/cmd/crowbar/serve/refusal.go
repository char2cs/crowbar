package serve

import (
	"errors"
	"io/fs"
	"log/slog"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/core/gateway"
)

const (
	saidRunning  = "Crowbar is already running with this home folder. Quit the other copy, or set CROWBAR_HOME to another folder."
	saidReadOnly = "Crowbar cannot write to its home folder. Check its permissions, or set CROWBAR_HOME to a folder you can write to."
)

type refusal struct {
	said  string
	cause error
}

func (r refusal) Error() string { return r.said }

func (r refusal) Unwrap() error { return r.cause }

func explain(
	err error,
) error {
	said, known := plainly(err)
	if !known {
		return err
	}
	slog.Error("daemon: failed to start", "component", "daemon", "err", err)
	return refusal{said: said, cause: err}
}

func plainly(
	err error,
) (
	said string,
	known bool,
) {
	if errors.Is(err, gateway.ErrDaemonRunning) {
		return saidRunning, true
	}
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS) {
		return saidReadOnly, true
	}
	return "", false
}
