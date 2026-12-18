package fake

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Placement struct {
	mu     sync.Mutex
	Fail   error
	Placed []Placed
	Paths  map[string]string
	States map[string]folder.State
	Owners map[string]string
}

func (p *Placement) Place(
	_ context.Context,
	space string,
	id domain.ThreadID,
	placement folder.Placement,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Fail != nil {
		return p.Fail
	}
	p.Placed = append(p.Placed, Placed{Space: space, Thread: id, Placement: placement})
	return nil
}

func (p *Placement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.Paths[folderID], nil
}

func (p *Placement) State(
	_ context.Context,
	folderID string,
) (
	folder.State,
	error,
) {
	if state, ok := p.States[folderID]; ok {
		return state, nil
	}
	return folder.Ready(), nil
}

func (p *Placement) Owner(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.Owners[folderID], nil
}
