package starting

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

func (s Starting) Stop(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	if err := s.deps.Keys.Cancel(ctx, owner, key); err != nil {
		return fmt.Errorf("background: stop %q of %s: %w", key, owner, err)
	}
	found, err := s.owned(ctx, owner, s.deps.Keys.Thread(owner, key))
	if errors.Is(err, record.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("background: stop %q of %s: %w", key, owner, err)
	}
	if err := s.halt(ctx, found, prompt.ReasonStopped); err != nil {
		return fmt.Errorf("background: stop %q of %s: %w", key, owner, err)
	}
	return nil
}

func (s Starting) HaltOwned(
	ctx context.Context,
	owner extension.ID,
) error {
	records, err := s.deps.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("background: halt the chats of %s: %w", owner, err)
	}
	var failures []error
	for _, found := range records {
		if found.CreatedBy == owner.String() {
			failures = append(failures, s.haltBusy(ctx, found))
		}
	}
	if err := errors.Join(failures...); err != nil {
		return fmt.Errorf("background: halt the chats of %s: %w", owner, err)
	}
	return nil
}

func (s Starting) haltBusy(
	ctx context.Context,
	found record.Record,
) error {
	verdict, err := s.deps.Judge.Of(ctx, found.ID)
	if err != nil || verdict.State == background.StateQuiet {
		return err
	}
	return s.halt(ctx, found, prompt.ReasonExtensionOff)
}

func (s Starting) halt(
	ctx context.Context,
	found record.Record,
	cause string,
) error {
	if err := s.deps.Arm(ctx, found.ID, 0); err != nil {
		return err
	}
	if err := s.settleUnsent(ctx, found, cause); err != nil {
		return err
	}
	defer s.deps.Changed(found.ID)
	return s.deps.Halt(ctx, found.ID, cause)
}

func (s Starting) settleUnsent(
	ctx context.Context,
	found record.Record,
	cause string,
) error {
	if found.Prompt == "" || record.StateOf(found) == record.StateFailed {
		return nil
	}
	if record.StateOf(found) == record.StatePending {
		if _, err := s.deps.Records.Apply(ctx, starter.Ready{ThreadID: found.ID}); err != nil {
			return err
		}
	}
	_, _, err := s.deps.Ledger.Do(ctx, found.ID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return unsentRows(st, found, cause)
	})
	return err
}

func unsentRows(
	st ledger.State,
	found record.Record,
	cause string,
) (
	[]ledger.Row,
	error,
) {
	_, ran := st.LastTurn()
	_, sent := st.LastPrompt()
	if ran || sent {
		return nil, nil
	}
	request := firstRequest(found.ID)
	message, err := ledger.NewRow(ledger.KindUserMessage, uuid.NewString(), "", prompt.UserMessage{
		RequestID: request, Text: found.Prompt, Origin: prompt.OriginCrowbar, Sender: background.AuthorExtension,
	})
	if err != nil {
		return nil, err
	}
	settled, err := ledger.NewRow(ledger.KindPromptSettled, "", "", prompt.Settled{RequestID: request, Reason: cause})
	return []ledger.Row{message, settled}, err
}
