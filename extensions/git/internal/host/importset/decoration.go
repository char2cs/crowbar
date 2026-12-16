//go:build tinygo

package importset

import (
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func decorationImports() decoration.Imports {
	return decoration.Imports{
		Get:   witdecorations.Get,
		Set:   witdecorations.Set,
		Clear: witdecorations.Clear,
	}
}
