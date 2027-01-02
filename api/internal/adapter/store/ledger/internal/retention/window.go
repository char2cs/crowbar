package retention

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const rowOverhead = 200

const scanRowLimit = 4096

const wholeTurnsStretch = 2

type window struct {
	db *gorm.DB
}

func NewReader(
	db *gorm.DB,
) Reader {
	return &window{db: db}
}

func (s *window) Window(
	ctx context.Context,
	chatID string,
	spec ledgerrow.WindowSpec,
) (
	after int64,
	err error,
) {
	upto, err := s.windowHead(ctx, chatID, spec)
	if err != nil {
		return 0, err
	}
	after, err = s.windowFloor(ctx, chatID, upto, spec)
	if err != nil {
		return 0, err
	}
	if after <= 0 {
		return 0, nil
	}
	return s.wholeTurns(ctx, chatID, after, upto, spec)
}

func (s *window) windowHead(
	ctx context.Context,
	chatID string,
	spec ledgerrow.WindowSpec,
) (
	upto int64,
	err error,
) {
	if spec.Upto > 0 {
		return spec.Upto, nil
	}
	err = s.db.WithContext(ctx).Raw(
		`SELECT COALESCE(MAX(seq), 0) FROM chat_ledger WHERE chat_id = ?`, chatID,
	).Scan(&upto).Error
	if err != nil {
		return 0, fmt.Errorf("ledger: window %s: head: %w", chatID, err)
	}
	return upto, nil
}

func (s *window) windowFloor(
	ctx context.Context,
	chatID string,
	upto int64,
	spec ledgerrow.WindowSpec,
) (
	after int64,
	err error,
) {
	if spec.Rows > 0 {
		after = upto - spec.Rows
	}
	if spec.Bytes > 0 {
		cut, err := s.bytesCut(ctx, chatID, upto, spec)
		if err != nil {
			return 0, err
		}
		after = max(after, cut)
	}
	return min(after, upto-1), nil
}

func (s *window) wholeTurns(
	ctx context.Context,
	chatID string,
	after int64,
	upto int64,
	spec ledgerrow.WindowSpec,
) (
	whole int64,
	err error,
) {
	var reach int64
	if spec.Bytes > 0 {
		spec.Bytes *= wholeTurnsStretch
		if reach, err = s.bytesCut(ctx, chatID, upto, spec); err != nil {
			return 0, err
		}
	}
	whole, err = s.widen(ctx, chatID, after, upto, reach)
	if err != nil {
		return 0, err
	}
	if whole < reach {
		return after, nil
	}
	return whole, nil
}

func (s *window) widen(
	ctx context.Context,
	chatID string,
	after int64,
	upto int64,
	reach int64,
) (
	widened int64,
	err error,
) {
	held := map[string]struct{}{}
	for after >= reach {
		missing, err := s.turnsAfter(ctx, chatID, after, upto, held)
		if err != nil {
			return 0, err
		}
		if len(missing) == 0 {
			return after, nil
		}
		first, err := s.firstOf(ctx, chatID, missing)
		if err != nil {
			return 0, err
		}
		for _, id := range missing {
			held[id] = struct{}{}
		}
		after = min(after, first-1)
	}
	return after, nil
}

func sentSize(caps ledgerrow.PreviewCaps) (
	expression string,
	args []any,
) {
	var sized strings.Builder
	for _, kind := range ledgerrow.PreviewKinds() {
		limit := caps.Of(kind)
		if limit <= 0 {
			continue
		}
		sized.WriteString(" WHEN kind = ? THEN MIN(length(body), ?)")
		args = append(args, string(kind), limit)
	}
	if len(args) == 0 {
		return "length(body)", nil
	}
	return "CASE" + sized.String() + " ELSE length(body) END", args
}

func (s *window) bytesCut(
	ctx context.Context,
	chatID string,
	upto int64,
	spec ledgerrow.WindowSpec,
) (
	cut int64,
	err error,
) {
	floor := max(upto-scanRowLimit, 0)
	size, args := sentSize(spec.Preview)
	args = append(args, rowOverhead, chatID, floor, upto, spec.Bytes)
	var oldest *int64
	err = s.db.WithContext(ctx).Raw(
		`SELECT MIN(seq) FROM (
			SELECT seq, SUM(`+size+` + ?)
				OVER (ORDER BY seq DESC) AS size FROM chat_ledger
			WHERE chat_id = ? AND seq > ? AND seq <= ?) WHERE size <= ?`,
		args...,
	).Scan(&oldest).Error
	if err != nil {
		return 0, fmt.Errorf("ledger: window %s: bytes: %w", chatID, err)
	}
	if oldest == nil {
		return upto - 1, nil
	}
	return *oldest - 1, nil
}

func (s *window) firstOf(
	ctx context.Context,
	chatID string,
	turnIDs []string,
) (
	first int64,
	err error,
) {
	var oldest *int64
	err = s.db.WithContext(ctx).Raw(
		`SELECT MIN(seq) FROM chat_ledger WHERE chat_id = ? AND turn_id IN ?`, chatID, turnIDs,
	).Scan(&oldest).Error
	if err != nil {
		return 0, fmt.Errorf("ledger: window %s: first row: %w", chatID, err)
	}
	if oldest == nil {
		return 1, nil
	}
	return *oldest, nil
}

func (s *window) turnsAfter(
	ctx context.Context,
	chatID string,
	after int64,
	upto int64,
	held map[string]struct{},
) (
	missing []string,
	err error,
) {
	var ids []string
	err = s.db.WithContext(ctx).Raw(
		`SELECT DISTINCT turn_id FROM chat_ledger WHERE chat_id = ? AND seq > ? AND seq <= ? AND turn_id != ''`, chatID, after, upto,
	).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("ledger: window %s: turns after %d: %w", chatID, after, err)
	}
	missing = ids[:0]
	for _, id := range ids {
		if _, ok := held[id]; !ok {
			missing = append(missing, id)
		}
	}
	return missing, nil
}
