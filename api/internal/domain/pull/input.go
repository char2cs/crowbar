package pull

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Input struct {
	Ext      extension.ID
	Space    string
	Folder   string
	OwnerKey string
}
