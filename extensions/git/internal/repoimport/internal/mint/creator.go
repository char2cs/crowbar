package mint

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Creator interface {
	Create(
		req locale.Request,
		top string,
	) (
		stored folder.Stored,
		err error,
	)
	Mint(
		space string,
		stored folder.Stored,
	) (
		minted folder.Stored,
		err error,
	)
	Upsert(
		space string,
		spec folder.Spec,
		rev uint64,
	) (
		stored folder.Stored,
		err error,
	)
}
