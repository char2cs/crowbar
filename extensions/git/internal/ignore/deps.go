package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/collect"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type Deps struct {
	Files    listing.Files
	Runner   collect.Runner
	Patterns collect.Patterns
	Badges   badge.Badges
}
