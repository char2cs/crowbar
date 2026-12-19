package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Intake interface {
	Receive(src string) (incoming string, err error)
	Wasm(id domain.ExtensionID) ([]byte, error)
}
