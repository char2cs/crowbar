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
	typed, ok := tx.(Tx)
	if !ok {
		return fmt.Errorf("outbox: append: %w: %T", ErrUnsupportedTx, tx)
	}
	conn, err := connOf(typed.Native())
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
