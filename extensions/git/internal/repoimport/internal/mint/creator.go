package mint

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Creator interface {
	Create(
		req locale.Request,
		top string,
	) (
		stored store.Entry,
		err error,
	)
	Mint(
		space string,
		stored store.Entry,
	) (
		minted store.Entry,
		err error,
	)
	Upsert(
		space string,
		spec record.Spec,
		rev uint64,
	) (
		stored store.Entry,
		err error,
	)
}
