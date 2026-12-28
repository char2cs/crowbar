package ledger

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

const (
	callBody   = `CAST(body AS TEXT)`
	callInput  = `json_extract(` + callBody + `, '$.inputRef')`
	callResult = `json_extract(` + callBody + `, '$.resultRef')`
	isCall     = `kind = 'tool_call' AND json_valid(` + callBody + `)`
	isTornCall = `kind = 'tool_call' AND NOT json_valid(` + callBody + `)`
	heldRefs   = `SELECT ` + callInput + ` FROM chat_ledger WHERE ` + isCall + ` AND ` + callInput + ` IN (SELECT value FROM json_each(@refs))
		UNION
		SELECT ` + callResult + ` FROM chat_ledger WHERE ` + isCall + ` AND ` + callResult + ` IN (SELECT value FROM json_each(@refs))`
	tornCalls = `SELECT body FROM chat_ledger WHERE ` + isTornCall
)

func (s *reader) BlobRefs(
	ctx context.Context,
	chatID string,
) (
	refs []string,
	err error,
) {
	rows, err := s.Read(ctx, chatID, 0, 0)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		refs = append(refs, toolCallRefs(r)...)
	}
	return refs, nil
}

func toolCallRefs(r ledgerrow.Row) (refs []string) {
	if r.Kind != ledgerrow.KindToolCall {
		return nil
	}
	body, err := ledgerrow.DecodeBody[tool.Call](r)
	if err != nil {
		return nil
	}
	for _, ref := range []string{body.InputRef, body.ResultRef} {
		if ref != "" {
			refs = append(refs, ref)
		}
	}
	return refs
}

func (s *reader) RefsInUse(
	ctx context.Context,
	refs []string,
) (
	inUse map[string]bool,
	err error,
) {
	held, err := s.readableRefs(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("ledger: refs in use: %w", err)
	}
	torn, err := s.tornRefs(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("ledger: refs in use: torn calls: %w", err)
	}
	inUse = make(map[string]bool, len(held)+len(torn))
	for _, ref := range append(held, torn...) {
		inUse[ref] = true
	}
	return inUse, nil
}

func (s *reader) readableRefs(
	ctx context.Context,
	refs []string,
) (
	held []string,
	err error,
) {
	wanted, err := json.Marshal(refs)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Raw(heldRefs, sql.Named("refs", string(wanted))).Scan(&held).Error
	return held, err
}

func (s *reader) tornRefs(
	ctx context.Context,
	refs []string,
) (
	held []string,
	err error,
) {
	var bodies [][]byte
	if err = s.db.WithContext(ctx).Raw(tornCalls).Scan(&bodies).Error; err != nil {
		return nil, err
	}
	for _, body := range bodies {
		held = append(held, namedIn(body, refs)...)
	}
	return held, nil
}

func namedIn(
	body []byte,
	refs []string,
) (
	named []string,
) {
	for _, ref := range refs {
		if bytes.Contains(body, []byte(ref)) {
			named = append(named, ref)
		}
	}
	return named
}
