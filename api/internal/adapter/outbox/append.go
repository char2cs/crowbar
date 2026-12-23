package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"gorm.io/gorm"
)

const (
	insertFact = "INSERT INTO outbox (fact) VALUES (?)"
	batchRows  = 100
)

var ErrUnsupportedTx = errors.New("outbox: transaction is neither gorm nor sql")

func Append(
	ctx context.Context,
	tx any,
	fact []byte,
) error {
	return AppendAll(ctx, tx, [][]byte{fact})
}

func AppendAll(
	ctx context.Context,
	tx any,
	facts [][]byte,
) error {
	native := tx
	if typed, ok := tx.(Tx); ok {
		native = typed.Native()
	}
	conn, err := connOf(native)
	if err != nil {
		return fmt.Errorf("outbox: append: %w", err)
	}
	for batch := range slices.Chunk(facts, batchRows) {
		if err := insert(ctx, conn, batch); err != nil {
			return fmt.Errorf("outbox: append: %w", err)
		}
	}
	return nil
}

func insert(
	ctx context.Context,
	conn execer,
	facts [][]byte,
) error {
	args := make([]any, 0, len(facts))
	for _, fact := range facts {
		args = append(args, fact)
	}
	_, err := conn.ExecContext(ctx, insertFact+strings.Repeat(", (?)", len(facts)-1), args...)
	return err
}

func connOf(
	native any,
) (
	conn execer,
	err error,
) {
	switch n := native.(type) {
	case *gorm.DB:
		return n.Statement.ConnPool, nil
	case *sql.Tx:
		return n, nil
	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedTx, native)
	}
}
