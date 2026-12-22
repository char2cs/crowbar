package index

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

var ErrSessionClaimed = errors.New("ledger: session is bound to another chat")

type Key struct{ provider, sessionID string }

func Moved(rows []ledgerrow.Row) (away map[Key]struct{}) {
	away = map[Key]struct{}{}
	for _, r := range rows {
		if key, moved := movedSession(r); moved {
			away[key] = struct{}{}
		}
	}
	return away
}

func movedSession(r ledgerrow.Row) (
	key Key,
	moved bool,
) {
	if r.Kind != ledgerrow.KindSessionLost {
		return Key{}, false
	}
	body, err := ledgerrow.DecodeBody[ledgersession.Lost](r)
	if err != nil || body.MovedTo == "" {
		return Key{}, false
	}
	return Key{body.Provider, body.SessionID}, true
}

func Session(
	tx *gorm.DB,
	chatID string,
	r ledgerrow.Row,
	moved map[Key]struct{},
) error {
	if r.Kind == ledgerrow.KindSessionLost {
		return indexLost(tx, chatID, r)
	}
	if r.Kind != ledgerrow.KindSessionBound {
		return nil
	}
	return indexBound(tx, chatID, r, moved)
}

func indexLost(
	tx *gorm.DB,
	chatID string,
	r ledgerrow.Row,
) error {
	body, err := ledgerrow.DecodeBody[ledgersession.Lost](r)
	if err != nil || body.MovedTo == "" {
		return err
	}
	return passSession(tx, Key{body.Provider, body.SessionID}, chatID, body.MovedTo)
}

func indexBound(
	tx *gorm.DB,
	chatID string,
	r ledgerrow.Row,
	moved map[Key]struct{},
) error {
	body, err := ledgerrow.DecodeBody[ledgersession.Bound](r)
	if err != nil {
		return err
	}
	key := Key{body.Provider, body.SessionID}
	taken := body.Cause == ledgersession.CauseMoved
	_, away := moved[key]
	if !taken && away {
		return nil
	}
	if taken {
		if err := passSession(tx, key, body.From, chatID); err != nil {
			return err
		}
	}
	if err := claimSession(tx, chatID, key); err != nil {
		return err
	}
	return indexRelay(tx, chatID, body)
}

func passSession(
	tx *gorm.DB,
	key Key,
	from string,
	to string,
) error {
	err := tx.Exec(`UPDATE chat_ledger_sessions SET chat_id = ? WHERE provider = ? AND session_id = ? AND chat_id = ?`,
		to, key.provider, key.sessionID, from).Error
	if err != nil {
		return fmt.Errorf("session index: pass on: %w", err)
	}
	return nil
}

func claimSession(
	tx *gorm.DB,
	chatID string,
	key Key,
) error {
	claim := tx.Exec(`INSERT INTO chat_ledger_sessions (provider, session_id, chat_id) VALUES (?, ?, ?)
		ON CONFLICT(provider, session_id) DO NOTHING`, key.provider, key.sessionID, chatID)
	if claim.Error != nil {
		return fmt.Errorf("session index: %w", claim.Error)
	}
	if claim.RowsAffected == 1 {
		return nil
	}
	var owners []string
	if err := tx.Raw(`SELECT chat_id FROM chat_ledger_sessions WHERE provider = ? AND session_id = ?`,
		key.provider, key.sessionID).Scan(&owners).Error; err != nil {
		return fmt.Errorf("session owner: %w", err)
	}
	if len(owners) != 1 || owners[0] != chatID {
		return fmt.Errorf("%s %s: %w", key.provider, key.sessionID, ErrSessionClaimed)
	}
	return nil
}

func indexRelay(
	tx *gorm.DB,
	chatID string,
	body session.Bound,
) error {
	if body.RelayID == "" {
		return nil
	}
	err := tx.Exec(`INSERT INTO chat_ledger_relays (relay_id, chat_id) VALUES (?, ?)
		ON CONFLICT(relay_id) DO NOTHING`, body.RelayID, chatID).Error
	if err != nil {
		return fmt.Errorf("relay index: %w", err)
	}
	if body.Cause != session.CauseMoved {
		return nil
	}
	err = tx.Exec(`UPDATE chat_ledger_relays SET chat_id = ? WHERE relay_id = ? AND chat_id = ?`,
		chatID, body.RelayID, body.From).Error
	if err != nil {
		return fmt.Errorf("relay index: pass on: %w", err)
	}
	return nil
}
