package lifecycle

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ShellstopStopper struct {
	store   port.Ledger
	text    *ShellstopText
	prompts CapabilitiesPrompts
}

func NewShellstopStopper(
	store port.Ledger,
	text *ShellstopText,
	prompts CapabilitiesPrompts,
) *ShellstopStopper {
	return &ShellstopStopper{store: store, text: text, prompts: prompts}
}

func (s *ShellstopStopper) Stop(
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
	if err = s.prompts.Submit(ctx, threadID, text, requestID); err != nil {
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
) func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error) {
	return func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		shell, known := st.ShellOf(shellID)
		stoppable := known && shell.Live() && !shell.Stopping
		if !stoppable {
			return nil, nil
		}
		row, err := transcript.LedgerNewRow(transcript.LedgerKindShell, shell.TurnID, shell.Scope,
			transcript.AliasLedgerShellBody{Phase: transcript.LedgerShellStopping, ShellID: shellID})
		return []transcript.AliasLedgerRow{row}, err
	}
}
