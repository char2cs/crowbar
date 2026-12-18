package crash

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	stateDirName = "state"
	storeDirName = "store"
	ledgerFile   = "agents.db"
	brokenTime   = "not-a-time"
	firstRowSeq  = 1
)

var ErrNoLedgerRow = errors.New("fault: the chat has no first ledger row to corrupt")

func LedgerPath(
	root string,
) (
	path string,
) {
	return filepath.Join(sandbox.CrowbarDirIn(root), stateDirName, storeDirName, ledgerFile)
}

type CorruptLedger struct {
	host *boot.Host
	root string
}

func NewCorruptLedger(
	host *boot.Host,
	root string,
) CorruptLedger {
	return CorruptLedger{host: host, root: root}
}

func (c CorruptLedger) Inject(
	ctx context.Context,
	on string,
) error {
	if err := c.host.Stop(ctx); err != nil {
		return fmt.Errorf("corrupt ledger of %s: %w", on, err)
	}
	if err := c.corrupt(ctx, on); err != nil {
		return fmt.Errorf("corrupt ledger of %s: %w", on, err)
	}
	if err := c.host.Boot(ctx); err != nil {
		return fmt.Errorf("corrupt ledger of %s: %w", on, err)
	}
	return nil
}

func (c CorruptLedger) corrupt(
	ctx context.Context,
	chat string,
) (
	err error,
) {
	db, err := gorm.Open(sqlite.Open(LedgerPath(c.root)), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("open ledger: %w", err)
	}
	defer func() {
		sqlDB, closeErr := db.DB()
		if closeErr == nil {
			closeErr = sqlDB.Close()
		}
		err = errors.Join(err, closeErr)
	}()
	update := db.WithContext(ctx).Exec(`UPDATE chat_ledger SET at = ? WHERE chat_id = ? AND seq = ?`, brokenTime, chat, firstRowSeq)
	if update.Error != nil {
		return fmt.Errorf("update ledger: %w", update.Error)
	}
	if update.RowsAffected != 1 {
		return ErrNoLedgerRow
	}
	return nil
}
