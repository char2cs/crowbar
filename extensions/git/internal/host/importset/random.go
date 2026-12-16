//go:build tinygo

package importset

import (
	wasirandom "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/random/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
)

func randomImports() random.Imports {
	return random.Imports{Bytes: wasirandom.GetRandomBytes}
}
