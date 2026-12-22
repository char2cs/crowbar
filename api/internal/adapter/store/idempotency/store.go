package idempotency

import (
	"context"
	"errors"
	"fmt"
	"time"

	domain "github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	TTL = 24 * time.Hour

	byKey         = "client = ? AND key = ?"
	expiredByKey  = "client = ? AND key = ? AND expires_at <= ?"
	expiredBefore = "expires_at <= ?"
)

var ErrNotReserved = errors.New("idempotency key is not reserved")

type Store struct {
	db    *gorm.DB
	clock Clock
}

func New(
	db *gorm.DB,
	clock Clock,
) (
	*Store,
	error,
) {
	if err := db.AutoMigrate(&Record{}); err != nil {
		return nil, fmt.Errorf("idempotency: migrate: %w", err)
	}
	return &Store{db: db, clock: clock}, nil
}

func (s *Store) Begin(
	ctx context.Context,
	client string,
	key string,
	digest string,
) (
	begin Begin,
	err error,
) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (txErr error) {
		begin, txErr = s.begin(tx, client, key, digest)
		return txErr
	})
	return begin, err
}

func (s *Store) begin(
	tx *gorm.DB,
	client string,
	key string,
	digest string,
) (
	Begin,
	error,
) {
	now := s.clock.Now()
	dropped := tx.Where(expiredByKey, client, key, now.UnixNano()).Delete(&Record{})
	if dropped.Error != nil {
		return Begin{}, fmt.Errorf("idempotency: drop expired: %w", dropped.Error)
	}
	fresh := Record{
		Client:    client,
		Key:       key,
		Digest:    digest,
		ExpiresAt: now.Add(TTL).UnixNano(),
	}
	inserted := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&fresh)
	if inserted.Error != nil {
		return Begin{}, fmt.Errorf("idempotency: reserve: %w", inserted.Error)
	}
	if inserted.RowsAffected == 1 {
		return Begin{State: Reserved}, nil
	}
	return existing(tx, client, key, digest)
}

func existing(
	tx *gorm.DB,
	client string,
	key string,
	digest string,
) (
	Begin,
	error,
) {
	var held Record
	if err := tx.Where(byKey, client, key).First(&held).Error; err != nil {
		return Begin{}, fmt.Errorf("idempotency: read: %w", err)
	}
	if held.Digest != digest {
		return Begin{}, &ConflictError{Client: client, Key: key}
	}
	if held.Done {
		return Begin{State: Completed, Result: held.Result}, nil
	}
	return Begin{State: Pending}, nil
}

func (s *Store) Complete(
	ctx context.Context,
	client string,
	key string,
	result []byte,
) error {
	done := s.db.WithContext(ctx).
		Model(&Record{}).
		Where(byKey, client, key).
		Updates(map[string]any{"result": result, "done": true})
	if done.Error != nil {
		return fmt.Errorf("idempotency: complete: %w", done.Error)
	}
	if done.RowsAffected == 0 {
		return fmt.Errorf("idempotency: complete client %s key %s: %w", client, key, ErrNotReserved)
	}
	return nil
}

func (s *Store) Expire(
	ctx context.Context,
) (
	int64,
	error,
) {
	swept := s.db.WithContext(ctx).
		Where(expiredBefore, s.clock.Now().UnixNano()).
		Delete(&Record{})
	if swept.Error != nil {
		return 0, fmt.Errorf("idempotency: expire: %w", swept.Error)
	}
	return swept.RowsAffected, nil
}

func (s *Store) Reserve(
	ctx context.Context,
	client string,
	key string,
) (
	outcome domain.Outcome,
	err error,
) {
	begin, err := s.Begin(ctx, client, key, "")
	if err != nil {
		return domain.Outcome{}, fmt.Errorf("idempotency: reserve: %w", err)
	}
	return domain.Outcome{State: stateOf(begin.State), Result: begin.Result}, nil
}

func stateOf(
	state State,
) (
	mapped domain.State,
) {
	switch state {
	case Completed:
		return domain.Completed
	case Pending:
		return domain.Pending
	case Reserved:
		return domain.Reserved
	default:
		return domain.Reserved
	}
}
