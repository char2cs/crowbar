package rowaction

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Rows interface {
	Offer(facts Facts)
	OfferListed(
		facts Facts,
		listed []checkout.Entry,
	)
}
