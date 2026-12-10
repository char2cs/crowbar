package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func opens(
	declared *manifest.Opens,
) *contribution.Opens {
	if declared == nil {
		return nil
	}
	return &contribution.Opens{
		Modal:     declared.Modal,
		OnClose:   declared.OnClose,
		When:      declared.When,
		NewThread: newThread(declared.NewThread),
		IDETab:    declared.IDETab,
		Sidebar:   declared.Sidebar,
	}
}

func newThread(
	declared *manifest.NewThreadOpen,
) *contribution.NewThreadOpen {
	if declared == nil {
		return nil
	}
	return &contribution.NewThreadOpen{Mode: declared.Mode}
}
