package retention

import (
	"context"
	"fmt"
	"math"

	"gorm.io/gorm"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const rowOverhead = 200

const scanRowLimit = 4096

type Reader struct {
	db *gorm.DB
}

func NewReader(
	db *gorm.DB,
) *Reader {
	return &Reader{db: db}
}

func (s *Reader) Window(
	ctx context.Context,
	chatID string,
	spec ledgerrow.WindowSpec,
	keep []string,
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
	return s.widen(ctx, chatID, after, upto, keep)
}

func (s *Reader) windowHead(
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

func (s *Reader) windowFloor(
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

func (s *Reader) widen(
	ctx context.Context,
	chatID string,
	after int64,
	upto int64,
	keep []string,
) (
	widened int64,
	err error,
) {
	held := map[string]struct{}{}
	want, err := s.turnsAfter(ctx, chatID, after, upto, held)
	if err != nil {
		return 0, err
	}
	want = append(want, keep...)
	for len(want) > 0 {
		first, err := s.firstOf(ctx, chatID, want)
		if err != nil {
			return 0, err
		}
		for _, id := range want {
			held[id] = struct{}{}
		}
		after = min(after, first-1)
		if want, err = s.turnsAfter(ctx, chatID, after, upto, held); err != nil {
			return 0, err
		}
	}
	return max(after, 0), nil
}

func previewBudget(spec ledgerrow.WindowSpec) (
	previewCap int64,
	kinds []string,
) {
	if spec.PreviewCap <= 0 {
		return math.MaxInt64, []string{""}
	}
	kinds = []string{}
	for _, k := range ledgerrow.PreviewKinds() {
		kinds = append(kinds, string(k))
	}
	return spec.PreviewCap, kinds
}

func (s *Reader) bytesCut(
	ctx context.Context,
	chatID string,
	upto int64,
	spec ledgerrow.WindowSpec,
) (
	cut int64,
	err error,
) {
	floor := max(upto-scanRowLimit, 0)
	previewCap, kinds := previewBudget(spec)
	var oldest *int64
	err = s.db.WithContext(ctx).Raw(
		`SELECT MIN(seq) FROM (
			SELECT seq, SUM(CASE WHEN kind IN ? THEN MIN(length(body), ?) ELSE length(body) END + ?)
				OVER (ORDER BY seq DESC) AS size FROM chat_ledger
			WHERE chat_id = ? AND seq > ? AND seq <= ?) WHERE size <= ?`,
		kinds, previewCap, rowOverhead, chatID, floor, upto, spec.Bytes,
	).Scan(&oldest).Error
	if err != nil {
		return 0, fmt.Errorf("ledger: window %s: bytes: %w", chatID, err)
	}
	if oldest == nil {
		return upto - 1, nil
	}
	return *oldest - 1, nil
}

func (s *Reader) firstOf(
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

func (s *Reader) turnsAfter(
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
