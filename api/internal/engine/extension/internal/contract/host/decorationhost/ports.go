package decorationhost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Ports struct {
	Store   Store
	Folders port.FolderLister
	Cover   ownership.Cover
	Panels  Panels
}
