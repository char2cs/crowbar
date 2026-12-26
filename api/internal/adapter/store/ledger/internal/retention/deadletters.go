package retention

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const maxDeadLetterPayload = 64 << 10

const MaxAge = 30 * 24 * time.Hour

const CountSQL = `SELECT count(*) FROM ledger_dead_letters WHERE reason IN ?`

type deadletters struct {
	db    *gorm.DB
	clock func() time.Time
}

func NewDeadletter(
	db *gorm.DB,
	clock func() time.Time,
) Deadletter {
	return &deadletters{db: db, clock: clock}
}

func (s *deadletters) DeadLetter(
	ctx context.Context,
	d ledgerrow.DeadLetter,
) error {
	payload, truncated := boundedPayload(d.Payload)
	err := s.db.WithContext(ctx).Exec(
		`INSERT INTO ledger_dead_letters (at, chat_id, runner_id, provider, event, reason, payload, truncated)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.clock().UnixMicro(), d.ChatID, d.RunnerID, d.Provider, d.Event, d.Reason, payload, truncated,
	).Error
	if err != nil {
		return fmt.Errorf("ledger: dead letter: %w", err)
	}
	return nil
}

func (s *deadletters) DeadLetterCount(
	ctx context.Context,
	reasons ...string,
) (
	n int,
	err error,
) {
	err = s.db.WithContext(ctx).Raw(CountSQL, reasons).Scan(&n).Error
	if err != nil {
		return 0, fmt.Errorf("ledger: dead letter count: %w", err)
	}
	return n, nil
}

func Purge(
	ctx context.Context,
	db *gorm.DB,
	clock func() time.Time,
) error {
	cutoff := clock().Add(-MaxAge).UnixMicro()
	if err := db.WithContext(ctx).Exec(`DELETE FROM ledger_dead_letters WHERE at < ?`, cutoff).Error; err != nil {
		return fmt.Errorf("purge dead letters: %w", err)
	}
	return nil
}

func boundedPayload(payload []byte) (
	bounded []byte,
	truncated bool,
) {
	if len(payload) > maxDeadLetterPayload {
		return payload[:maxDeadLetterPayload], true
	}
	if payload == nil {
		return []byte{}, false
	}
	return payload, false
}
