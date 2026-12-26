package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

type Features struct {
	SemTok   semtok.Support
	Commands map[string]bool
}
