package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const divergedReason = "replay diverged"

func (s *Store) Replay(
	ctx context.Context,
	key WriteKey,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	record, err := s.live(ctx, key.recordKey())
	if err != nil || record == nil {
		return nil, false, err
	}
	if record.Digest != digest(args) {
		return nil, false, fault.Invalid{Reason: divergedReason}
	}
	return record.Result, true, nil
}

func (s *Store) Remember(
	ctx context.Context,
	key WriteKey,
	args []byte,
	result []byte,
) error {
	return s.save(ctx, key.recordKey(), digest(args), result)
}

func digest(
	args []byte,
) string {
	sum := sha256.Sum256(args)
	return hex.EncodeToString(sum[:])
}
