package bundle

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Entry struct {
	ID        extension.ID
	OnAtStart bool
	Package   []byte
}
