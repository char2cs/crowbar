package terminal

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
)

const (
	terminateGrace = 3 * time.Second
	writeWait      = 10 * time.Second
)

func New(
	profileReader ProfileReader,
	profileWriter ProfileWriter,
	themes ThemeStore,
) *Engine {
	return &Engine{
		profileReader: profileReader,
		profileWriter: profileWriter,
		themes:        themes,
		renderer:      renderer{build: model.New},
		entries:       make(map[string]*sessionEntry),
		byOwner:       make(map[string]map[string]*sessionEntry),
	}
}
