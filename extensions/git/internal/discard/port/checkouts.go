package port

import "github.com/char2cs/crowbar/extensions/git/internal/checkout/note"

type Checkouts interface {
	Held(
		space string,
		root string,
	) (
		held []note.Note,
		err error,
	)
	Drop(
		space string,
		held note.Note,
	) error
	Forget(
		space string,
		path string,
	) error
}
