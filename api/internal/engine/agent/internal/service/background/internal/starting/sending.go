package starting

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

const (
	keySeparator = "\x00"
	firstKey     = "start"
	againKey     = "again"
)

func firstRequest(
	threadID string,
) string {
	return requestID(threadID, firstKey)
}

func attempt(
	st ledger.State,
	request string,
) (
	id string,
	landed bool,
) {
	for {
		sent, ok := st.Receipt(request)
		if !ok || !lost(sent) {
			return request, ok
		}
		request = requestID(request, againKey)
	}
}

func lost(
	sent prompt.Prompt,
) bool {
	cutOff := []string{
		prompt.ReasonDaemonRestart, prompt.ReasonRunnerExited, prompt.ReasonDeliveryFailed,
		prompt.ReasonNotStarted, prompt.ReasonNotAcknowledged,
	}
	return sent.Status == prompt.StatusSettled && !sent.Consumed && slices.Contains(cutOff, sent.Reason)
}

func requestID(
	threadID string,
	key string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(threadID+keySeparator+key)).String()
}

func (s Starting) Send(
	ctx context.Context,
	owner extension.ID,
	id thread.ID,
	key string,
	text string,
	limit time.Duration,
) error {
	if _, err := s.owned(ctx, owner, id.String()); err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	st, err := s.deps.Ledger.State(ctx, id.String())
	if err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	request, landed := attempt(st, requestID(id.String(), key))
	if landed {
		return nil
	}
	if err := s.requireQuiet(ctx, id.String()); err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	err = s.sending(ctx, id.String(), limit, func() error {
		sent := submission.WithSender(ctx, background.AuthorExtension)
		_, err := s.deps.Runs.Send(sent, id.String(), text, request, "", nil)
		return err
	})
	if err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	return nil
}

func (s Starting) requireQuiet(
	ctx context.Context,
	threadID string,
) error {
	verdict, err := s.deps.Judge.Of(ctx, threadID)
	if err != nil {
		return err
	}
	if !verdict.Quiet() {
		return submission.ErrBusy
	}
	return nil
}

func (s Starting) owned(
	ctx context.Context,
	owner extension.ID,
	threadID string,
) (
	record.Record,
	error,
) {
	found, err := s.deps.Records.Get(ctx, threadID)
	if err != nil {
		return record.Record{}, err
	}
	if !startedBy(found, owner) {
		return record.Record{}, ErrNotOwned
	}
	return found, nil
}

func startedBy(
	found record.Record,
	owner extension.ID,
) bool {
	return found.Background && found.CreatedBy == owner.String()
}
