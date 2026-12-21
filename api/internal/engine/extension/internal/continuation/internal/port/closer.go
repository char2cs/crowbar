package port

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Closer interface {
	Disable(owner extension.ID, name string)
	Shutdown()
}
