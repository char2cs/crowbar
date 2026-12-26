package row

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const scopeSeparator = "\x00"

var ErrMalformed = errors.New("ledger: malformed row")

var ErrUnreadable = problem.New(problem.Unavailable, "ledger: unreadable row")

type Row struct {
	ChatID  string          `json:"chatId"`
	Seq     int64           `json:"seq"`
	Kind    Kind            `json:"kind"`
	TurnID  string          `json:"turnId,omitempty"`
	Scope   string          `json:"scope,omitempty"`
	At      time.Time       `json:"at"`
	Body    json.RawMessage `json:"body"`
	Trimmed []string        `json:"trimmed,omitempty"`
}

func NewRow[B any](
	kind Kind,
	turnID,
	scope string,
	body B,
) (
	Row,
	error,
) {
	raw, err := json.Marshal(body)
	if err != nil {
		return Row{}, fmt.Errorf("ledger: new row: %s: %w", kind, err)
	}
	return Row{Kind: kind, TurnID: turnID, Scope: scope, Body: raw}, nil
}

func DecodeBody[B any](r Row) (
	body B,
	err error,
) {
	if err = json.Unmarshal(r.Body, &body); err != nil {
		return body, fmt.Errorf("ledger: decode %s body: %w", r.Kind, err)
	}
	return body, nil
}

func ScopedKey(
	scope,
	id string,
) string {
	return scope + scopeSeparator + id
}

func SplitScopedKey(key string) (
	scope,
	id string,
) {
	scope, id, _ = strings.Cut(key, scopeSeparator)
	return scope, id
}
