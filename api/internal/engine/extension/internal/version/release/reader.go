package release

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Reader interface {
	Manifest(id extension.ID) ([]byte, error)
	File(id extension.ID, name string) (data []byte, err error)
}
