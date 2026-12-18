package open

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Opens struct {
	Modal     string
	OnClose   string
	When      string
	NewThread *NewThreadOpen
	IDETab    string
	Sidebar   string
}

func From(
	declared *manifest.Opens,
) *Opens {
	if declared == nil {
		return nil
	}
	return &Opens{
		Modal:     declared.Modal,
		OnClose:   declared.OnClose,
		When:      declared.When,
		NewThread: newThreadFrom(declared.NewThread),
		IDETab:    declared.IDETab,
		Sidebar:   declared.Sidebar,
	}
}

func newThreadFrom(
	declared *manifest.NewThreadOpen,
) *NewThreadOpen {
	if declared == nil {
		return nil
	}
	return &NewThreadOpen{Mode: declared.Mode}
}
