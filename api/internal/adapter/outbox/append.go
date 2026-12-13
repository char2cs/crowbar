package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const insertFact = "INSERT INTO outbox (fact) VALUES (?)"

var ErrUnsupportedTx = errors.New("outbox: transaction is neither gorm nor sql")

func Append(
	ctx context.Context,
	tx any,
	fact []byte,
) error {
	native := tx
	if typed, ok := tx.(Tx); ok {
		native = typed.Native()
	}
	conn, err := connOf(native)
	if err != nil {
		return fmt.Errorf("outbox: append: %w", err)
	}
	if _, err := conn.ExecContext(ctx, insertFact, fact); err != nil {
		return fmt.Errorf("outbox: append: %w", err)
	}
	return nil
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
