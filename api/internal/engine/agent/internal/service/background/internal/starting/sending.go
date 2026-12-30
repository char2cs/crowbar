package starting

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

const (
	keySeparator = "\x00"
	firstKey     = "start"
)

func firstRequest(
	threadID string,
) string {
	return requestID(threadID, firstKey)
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
	request := requestID(id.String(), key)
	st, err := s.deps.Ledger.State(ctx, id.String())
	if err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	_, repeated := st.Receipt(request)
	sent := submission.WithSender(ctx, background.AuthorExtension)
	if _, err := s.deps.Runs.Send(sent, id.String(), text, request, "", nil); err != nil {
		return fmt.Errorf("background: send to %s: %w", id, err)
	}
	if repeated {
		return nil
	}
	return s.deps.Arm(ctx, id.String(), limit)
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
	if found.CreatedBy != owner.String() {
		return record.Record{}, ErrNotOwned
	}
	return found, nil
}
