package port

import "github.com/char2cs/crowbar/extensions/git/internal/checkout/note"

type Dropper interface {
	Drop(
		space string,
		held note.Note,
	) error
}
