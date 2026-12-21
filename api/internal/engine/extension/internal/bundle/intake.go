package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Intake interface {
	Receive(src string) (incoming string, err error)
	Wasm(id extension.ID) ([]byte, error)
}
