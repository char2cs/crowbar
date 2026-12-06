package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	IdempotencyTTL = 24 * time.Hour

	byKey         = "client = ? AND key = ?"
	expiredByKey  = "client = ? AND key = ? AND expires_at <= ?"
	expiredBefore = "expires_at <= ?"
)

var ErrIdempotencyNotReserved = errors.New("idempotency key is not reserved")

type IdempotencyStore struct {
	db    *gorm.DB
	clock IdempotencyClock
}

func NewIdempotencyStore(
	db *gorm.DB,
	clock IdempotencyClock,
) (
	*IdempotencyStore,
	error,
) {
	if err := db.AutoMigrate(&IdempotencyRecord{}); err != nil {
		return nil, fmt.Errorf("idempotency: migrate: %w", err)
	}
	return &IdempotencyStore{db: db, clock: clock}, nil
}

func (s *IdempotencyStore) Begin(
	ctx context.Context,
	client string,
	key string,
	digest string,
) (
	begin IdempotencyBegin,
	err error,
) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (txErr error) {
		begin, txErr = s.begin(tx, client, key, digest)
		return txErr
	})
	return begin, err
}

func (s *IdempotencyStore) begin(
	tx *gorm.DB,
	client string,
	key string,
	digest string,
) (
	IdempotencyBegin,
	error,
) {
	now := s.clock.Now()
	dropped := tx.Where(expiredByKey, client, key, now.UnixNano()).Delete(&IdempotencyRecord{})
	if dropped.Error != nil {
		return IdempotencyBegin{}, fmt.Errorf("idempotency: drop expired: %w", dropped.Error)
	}
	fresh := IdempotencyRecord{
		Client:    client,
		Key:       key,
		Digest:    digest,
		ExpiresAt: now.Add(IdempotencyTTL).UnixNano(),
	}
	inserted := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&fresh)
	if inserted.Error != nil {
		return IdempotencyBegin{}, fmt.Errorf("idempotency: reserve: %w", inserted.Error)
	}
	if inserted.RowsAffected == 1 {
		return IdempotencyBegin{State: IdempotencyReserved}, nil
	}
	return existing(tx, client, key, digest)
}

func existing(
	tx *gorm.DB,
	client string,
	key string,
	digest string,
) (
	IdempotencyBegin,
	error,
) {
	var held IdempotencyRecord
	if err := tx.Where(byKey, client, key).First(&held).Error; err != nil {
		return IdempotencyBegin{}, fmt.Errorf("idempotency: read: %w", err)
	}
	if held.Digest != digest {
		return IdempotencyBegin{}, &IdempotencyConflictError{Client: client, Key: key}
	}
	if held.Done {
		return IdempotencyBegin{State: IdempotencyCompleted, Result: held.Result}, nil
	}
	return IdempotencyBegin{State: IdempotencyPending}, nil
}

func (s *IdempotencyStore) Complete(
	ctx context.Context,
	client string,
	key string,
	result []byte,
) error {
	done := s.db.WithContext(ctx).
		Model(&IdempotencyRecord{}).
		Where(byKey, client, key).
		Updates(map[string]any{"result": result, "done": true})
	if done.Error != nil {
		return fmt.Errorf("idempotency: complete: %w", done.Error)
	}
	if done.RowsAffected == 0 {
		return fmt.Errorf("idempotency: complete client %s key %s: %w", client, key, ErrIdempotencyNotReserved)
	}
	return nil
}

func (s *IdempotencyStore) Expire(
	ctx context.Context,
) (
	int64,
	error,
) {
	swept := s.db.WithContext(ctx).
		Where(expiredBefore, s.clock.Now().UnixNano()).
		Delete(&IdempotencyRecord{})
	if swept.Error != nil {
		return 0, fmt.Errorf("idempotency: expire: %w", swept.Error)
	}
	return swept.RowsAffected, nil
}
