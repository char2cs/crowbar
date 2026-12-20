package setup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Lookup interface {
	Stored(
		space string,
		key string,
	) (
		stored store.Entry,
		found bool,
		err error,
	)
}

func NewLookup(listing store.Listing) Lookup {
	return &reader{listing: listing}
}
