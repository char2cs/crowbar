package lsp

import (
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
)

type Access struct {
	Assistant assistance.Assistant
	Actions   assistance.Actions
	Navigator navigation.Navigator
	Outline   navigation.Outline
	Commander server.Commander
	Lifecycle server.Lifecycle
	Opener    tracking.Opener
	Observer  tracking.Observer
}
