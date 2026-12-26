package index

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type relays struct {
	db *gorm.DB
}

func NewRelay(
	db *gorm.DB,
) Relay {
	return &relays{db: db}
}

func (s *relays) RelayOwner(
	ctx context.Context,
	relayID string,
) (
	chatID string,
	ok bool,
	err error,
) {
	var owners []string
	err = s.db.WithContext(ctx).Raw(
		`SELECT chat_id FROM chat_ledger_relays WHERE relay_id = ?`, relayID,
	).Scan(&owners).Error
	if err != nil {
		return "", false, fmt.Errorf("ledger: relay owner: %w", err)
	}
	if len(owners) == 0 {
		return "", false, nil
	}
	return owners[0], true, nil
}
