package version

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Reader interface {
	Manifest(id domain.ExtensionID) ([]byte, error)
	File(id domain.ExtensionID, name string) (data []byte, err error)
}
