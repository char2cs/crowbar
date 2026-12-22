package shell

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/google/uuid"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type stopping struct {
	store  ledgerport.Ledger
	text   Text
	submit func(ctx context.Context, threadID, text, requestID string) error
}

func NewStopper(
	store ledgerport.Ledger,
	text Text,
	submit func(ctx context.Context, threadID, text, requestID string) error,
) Stopper {
	return &stopping{store: store, text: text, submit: submit}
}

func (s *stopping) Stop(
	ctx context.Context,
	threadID string,
	shellID string,
) error {
	st, err := s.store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: stop shell: %w", err)
	}
	shell, known := st.ShellOf(shellID)
	if !known || !shell.Live() {
		return fmt.Errorf("lifecycle: stop shell: %q is not a running shell of this thread: %w", shellID, problem.ErrConflict)
	}
	if shell.Stopping {
		return nil
	}
	text, err := s.text.Of(ctx, threadID, shellID)
	if err != nil {
		return err
	}
	requestID := uuid.NewSHA1(uuid.NameSpaceOID, []byte(threadID+"/"+shellID)).String()
	if err = s.submit(ctx, threadID, text, requestID); err != nil {
		return fmt.Errorf("lifecycle: stop shell: %w", err)
	}
	_, _, err = s.store.Do(ctx, threadID, markStopping(shellID))
	if err != nil {
		return fmt.Errorf("lifecycle: stop shell: mark stopping: %w", err)
	}
	return nil
}

func markStopping(
	shellID string,
) func(ledger.State) ([]ledger.Row, error) {
	return func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		shell, known := st.ShellOf(shellID)
		stoppable := known && shell.Live() && !shell.Stopping
		if !stoppable {
			return nil, nil
		}
		row, err := ledger.NewRow(ledger.KindShell, shell.TurnID, shell.Scope,
			session.ShellBody{Phase: session.ShellStopping, ShellID: shellID})
		return []ledger.Row{row}, err
	}
}
