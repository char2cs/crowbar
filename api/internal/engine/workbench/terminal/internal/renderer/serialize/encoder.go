package serialize

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type Encoder interface {
	Serialize(
		in screen.Screen,
	) []byte
}
