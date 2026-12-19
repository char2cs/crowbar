package serialize

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type Serializer interface {
	Serialize(
		in screen.Screen,
	) []byte
}
