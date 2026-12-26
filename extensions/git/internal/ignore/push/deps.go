package push

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/collect"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

type Deps struct {
	Files    listing.Files
	Runner   collect.Runner
	Patterns collect.Patterns
	Badges   badge.Store
}
