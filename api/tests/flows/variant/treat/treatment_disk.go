package treat

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

var (
	ErrNoDisk       = errors.New("variant: no volume to fill in this session")
	ErrWroteOnFull  = errors.New("variant: the write succeeded on a full disk")
	ErrHalfOfAWrite = errors.New("variant: a failed write left something behind")
	ErrNeverFilled  = errors.New("variant: the flow made no write to refuse on a full disk")
)

type written struct {
	Tree  []refuse.SpaceTree
	Files map[string]string
}

func diskFullTreatment(
	session stage.Session,
	_ string,
) Plan {
	treatment := steadyTreatment()
	filled := false
	treatment.Attempt = func(
		ctx context.Context,
		step script.Step,
		run stage.Hook,
	) error {
		if filled || step.Post == nil {
			return run(ctx)
		}
		filled = true
		if err := refusedOnFullDisk(ctx, session, run); err != nil {
			return err
		}
		return run(ctx)
	}
	treatment.Settle = func(
		_ context.Context,
		whenErr error,
	) error {
		if whenErr == nil && !filled {
			return ErrNeverFilled
		}
		return whenErr
	}
	return treatment
}

func refusedOnFullDisk(
	ctx context.Context,
	session stage.Session,
	run stage.Hook,
) error {
	if session.Disk == nil {
		return ErrNoDisk
	}
	before, err := readWritten(ctx, session)
	if err != nil {
		return err
	}
	if err = session.Disk.Fill(); err != nil {
		return errors.Join(err, session.Disk.Free())
	}
	failed := run(ctx)
	if err = session.Disk.Free(); err != nil {
		return err
	}
	if failed == nil {
		return ErrWroteOnFull
	}
	if err = requireRefusal(failed); err != nil {
		return err
	}
	after, err := readWritten(ctx, session)
	if err != nil {
		return err
	}
	if !ledger.SameValue(after, before) {
		return fmt.Errorf("%w: before %v, after %v", ErrHalfOfAWrite, before, after)
	}
	return nil
}

func requireRefusal(
	failed error,
) error {
	if !errors.Is(failed, ledger.ErrUnexpected) {
		return fmt.Errorf("write on a full disk got no answer: %w", failed)
	}
	var answered *ledger.StatusError
	if errors.As(failed, &answered) && answered.Status >= http.StatusBadRequest {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrWroteOnFull, failed)
}

func readWritten(
	ctx context.Context,
	session stage.Session,
) (
	state written,
	err error,
) {
	if state.Tree, err = refuse.ReadTree(ctx, session); err != nil {
		return written{}, fmt.Errorf("read tree around a full disk: %w", err)
	}
	if state.Files, err = fileDigests(session.Root); err != nil {
		return written{}, fmt.Errorf("read files around a full disk: %w", err)
	}
	return state, nil
}

func fileDigests(
	root string,
) (
	digests map[string]string,
	err error,
) {
	digests = map[string]string{}
	if root == "" {
		return digests, nil
	}
	tree := os.DirFS(root)
	err = fs.WalkDir(tree, ".", digestInto(tree, digests))
	return digests, err
}

func digestInto(
	tree fs.FS,
	digests map[string]string,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			digests[path] = entry.Type().String()
			return nil
		}
		body, readErr := fs.ReadFile(tree, path)
		digests[path] = fmt.Sprintf("%x", sha256.Sum256(body))
		return readErr
	}
}
