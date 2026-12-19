package serialize

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type Func func(m screen.Screen) []byte

func (f Func) Serialize(
	m screen.Screen,
) []byte {
	return f(m)
}
