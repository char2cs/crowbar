package serve

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"os"
)

type Server interface {
	Open(id extension.ID, rel string) (*os.File, error)
	UIDigest(id extension.ID) (digest map[string]string, err error)
	Author(id extension.ID) (author string, err error)
}
