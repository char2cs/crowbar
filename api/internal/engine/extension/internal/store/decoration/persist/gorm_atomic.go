package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type gormAtomic struct {
	base store.Atomic[persisted.RevisionRecord, string]
}

func NewGormAtomic(
	base store.Atomic[persisted.RevisionRecord, string],
) persistport.Atomic {
	return &gormAtomic{base: base}
}

func (a *gormAtomic) Atomically(
	ctx context.Context,
	fn func(session persistport.Session) error,
) error {
	return a.base.Atomically(ctx, func(tx store.Tx[persisted.RevisionRecord, string]) error {
		db, ok := tx.Native().(*gorm.DB)
		if !ok {
			return fmt.Errorf("decoration: transaction is %T, not *gorm.DB", tx.Native())
		}
		return fn(persistport.Session{
			Entries:   gormEntries{db: db},
			Counter:   gormCounter{db: db},
			Scanner:   gormScanner{db: db},
			Revisions: gormRevisions{db: db},
		})
	})
}
