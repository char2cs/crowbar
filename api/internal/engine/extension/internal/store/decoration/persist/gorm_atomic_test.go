package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func fileKey(
	owner domain.ExtensionID,
	id string,
) subject.Key {
	return KeyOf(owner, SpaceOne, subject.TargetFile, id, "row.badges")
}

func TestGormAtomicRejectsForeignTransactions(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	atomic := persist.NewGormAtomic(NewForeignTransactions(db))

	err = atomic.Atomically(context.Background(), func(persistport.Session) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}
