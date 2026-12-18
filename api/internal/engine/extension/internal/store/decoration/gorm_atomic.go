package decoration

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type GormAtomic struct {
	base store.StoreAtomic[RevisionRecord, string]
}

func NewGormAtomic(
	base store.StoreAtomic[RevisionRecord, string],
) *GormAtomic {
	return &GormAtomic{base: base}
}

func (a *GormAtomic) Atomically(
	ctx context.Context,
	fn func(session Session) error,
) error {
	return a.base.Atomically(ctx, func(tx store.StoreTx[RevisionRecord, string]) error {
		db, ok := tx.Native().(*gorm.DB)
		if !ok {
			return fmt.Errorf("decoration: transaction is %T, not *gorm.DB", tx.Native())
		}
		return fn(Session{
			Entries:   gormEntries{db: db},
			Counter:   gormCounter{db: db},
			Scanner:   gormScanner{db: db},
			Revisions: gormRevisions{db: db},
		})
	})
}
