package ledger

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

var ErrSessionClaimed = errors.New("ledger: session is bound to another chat")

type sessionKey struct{ provider, sessionID string }

func movedAway(rows []ledger.Row) (away map[sessionKey]struct{}) {
	away = map[sessionKey]struct{}{}
	for _, r := range rows {
		if key, moved := movedSession(r); moved {
			away[key] = struct{}{}
		}
	}
	return away
}

func movedSession(r ledger.Row) (
	key sessionKey,
	moved bool,
) {
	if r.Kind != ledger.KindSessionLost {
		return sessionKey{}, false
	}
	body, err := ledger.DecodeBody[ledger.SessionLost](r)
	if err != nil || body.MovedTo == "" {
		return sessionKey{}, false
	}
	return sessionKey{body.Provider, body.SessionID}, true
}

func indexSession(
	tx *gorm.DB,
	chatID string,
	r ledger.Row,
	moved map[sessionKey]struct{},
) error {
	if r.Kind == ledger.KindSessionLost {
		return indexLost(tx, chatID, r)
	}
	if r.Kind != ledger.KindSessionBound {
		return nil
	}
	return indexBound(tx, chatID, r, moved)
}

func indexLost(
	tx *gorm.DB,
	chatID string,
	r ledger.Row,
) error {
	body, err := ledger.DecodeBody[ledger.SessionLost](r)
	if err != nil || body.MovedTo == "" {
		return err
	}
	return passSession(tx, sessionKey{body.Provider, body.SessionID}, chatID, body.MovedTo)
}

func indexBound(
	tx *gorm.DB,
	chatID string,
	r ledger.Row,
	moved map[sessionKey]struct{},
) error {
	body, err := ledger.DecodeBody[ledger.SessionBound](r)
	if err != nil {
		return err
	}
	key := sessionKey{body.Provider, body.SessionID}
	taken := body.Cause == ledger.CauseMoved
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
	key sessionKey,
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
	key sessionKey,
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
