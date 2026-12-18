package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type GormAtomic interface {
	Atomically(
		ctx context.Context,
		fn func(session persistport.Session) error,
	) error
}
type gormAtomic struct {
	base port.StoreAtomic[persisted.RevisionRecord, string]
}

func NewGormAtomic(
	base port.StoreAtomic[persisted.RevisionRecord, string],
) GormAtomic {
	return &gormAtomic{base: base}
}

func (a *gormAtomic) Atomically(
	ctx context.Context,
	fn func(session persistport.Session) error,
) error {
	return a.base.Atomically(ctx, func(tx port.StoreTx[persisted.RevisionRecord, string]) error {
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
