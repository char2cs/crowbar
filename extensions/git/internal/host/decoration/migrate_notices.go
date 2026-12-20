package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

func NewMigrateNotices(imports surface.Imports) alert.MigrateNotices {
	return alert.NewMigrateNotices(imports)
}
