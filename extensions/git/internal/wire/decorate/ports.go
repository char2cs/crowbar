package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/markstore"
)

type Ports struct {
	Decorations decoration.Decorate
	Settings    setting.Reader
	Marked      markstore.Paths
}
