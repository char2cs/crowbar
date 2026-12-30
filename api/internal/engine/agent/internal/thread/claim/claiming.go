package claim

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

const ownerSeparator = "\x00"

type claiming struct {
	cancelled record.Store[agent.ClaimCancellation, string]
	locks     Locks
	records   Records
}

func New(
	cancelled record.Store[agent.ClaimCancellation, string],
	locks Locks,
	records Records,
) Keys {
	return claiming{cancelled: cancelled, locks: locks, records: records}
}

func (c claiming) Thread(
	owner extension.ID,
	key string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(owner.String()+ownerSeparator+key)).String()
}

func (c claiming) Start(
	ctx context.Context,
	owner extension.ID,
	key string,
	begin func(ctx context.Context, threadID string) error,
) error {
	threadID := c.Thread(owner, key)
	unlock, err := c.locks.Lock(ctx, threadID)
	if err != nil {
		return fmt.Errorf("claim: start %q of %s: %w", key, owner, err)
	}
	defer unlock()
	found, err := c.cancelled.FindByKey(ctx, threadID)
	if err != nil {
		return fmt.Errorf("claim: start %q of %s: %w", key, owner, err)
	}
	if found != nil {
		return fmt.Errorf("claim: start %q of %s: %w", key, owner, ErrCancelled)
	}
	return begin(ctx, threadID)
}

func (c claiming) Cancel(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	threadID := c.Thread(owner, key)
	unlock, err := c.locks.Lock(ctx, threadID)
	if err != nil {
		return fmt.Errorf("claim: cancel %q of %s: %w", key, owner, err)
	}
	defer unlock()
	chatted, err := c.hasChat(ctx, threadID)
	if err != nil {
		return fmt.Errorf("claim: cancel %q of %s: %w", key, owner, err)
	}
	if chatted {
		return nil
	}
	cancellation := agent.ClaimCancellation{Thread: threadID, Owner: owner.String(), Key: key}
	if err := c.cancelled.Save(ctx, cancellation); err != nil {
		return fmt.Errorf("claim: cancel %q of %s: %w", key, owner, err)
	}
	return nil
}

func (c claiming) hasChat(
	ctx context.Context,
	threadID string,
) (
	bool,
	error,
) {
	_, err := c.records.Get(ctx, threadID)
	if errors.Is(err, modelrecord.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
