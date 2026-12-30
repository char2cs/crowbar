package open

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Contribution struct {
	Modal     string
	OnClose   string
	When      string
	NewThread *NewThread
	IDETab    string
	Sidebar   string
	Command   string
}

func From(
	declared *manifest.Opens,
) *Contribution {
	if declared == nil {
		return nil
	}
	return &Contribution{
		Modal:     declared.Modal,
		OnClose:   declared.OnClose,
		When:      declared.When,
		NewThread: newThreadFrom(declared.NewThread),
		IDETab:    declared.IDETab,
		Sidebar:   declared.Sidebar,
		Command:   declared.Command,
	}
}

func newThreadFrom(
	declared *manifest.NewThreadOpen,
) *NewThread {
	if declared == nil {
		return nil
	}
	return &NewThread{Mode: declared.Mode, Flow: declared.Flow}
}
