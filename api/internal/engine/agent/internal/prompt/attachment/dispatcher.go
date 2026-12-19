package attachment

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
)

type Dispatcher struct {
	homes store.Homes
	paths store.Paths
}

func NewDispatcher(
	homes store.Homes,
	paths store.Paths,
) *Dispatcher {
	return &Dispatcher{homes: homes, paths: paths}
}

func (d *Dispatcher) Dispatch(
	threadID string,
	text string,
) (
	string,
	error,
) {
	home, err := d.homes.Home()
	if err != nil {
		return "", fmt.Errorf("prompt: send: home: %w", err)
	}
	return Materialize(d.paths.AttachmentsDir(home, threadID), threadID, text), nil
}
