package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist/persisttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

var _ persistport.Atomic = (*persist.GormAtomic)(nil)

func fileKey(
	owner domain.ExtensionID,
	id string,
) subject.Key {
	return decorationtest.KeyOf(owner, decorationtest.SpaceOne, subject.TargetFile, id, "row.badges")
}

func TestGormAtomicRejectsForeignTransactions(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	atomic := persist.NewGormAtomic(persisttest.GormTransactions{Db: db, Foreign: true})

	err = atomic.Atomically(context.Background(), func(persistport.Session) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}
