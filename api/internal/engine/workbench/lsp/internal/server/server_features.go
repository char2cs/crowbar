package server

import "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"

type serverFeatures struct {
	semTok   semtok.Support
	commands map[string]bool
}
