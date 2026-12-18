package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func From(
	declared manifest.Action,
) Declaration {
	return Declaration{
		ID:        declared.ID,
		Surface:   declared.Surface,
		Placement: declared.Placement,
		Label:     declared.Label,
		Icon:      declared.Icon,
		Tooltip:   declared.Tooltip,
		Order:     declared.Order,
		Parent:    declared.Parent,
		On:        declared.On,
		Input:     directoryInput(declared.Input),
		Hold:      declared.Hold,
		Retry:     declared.Retry,
		Opens:     open.From(declared.Opens),
		Confirm:   confirm(declared.Confirm),
	}
}

func directoryInput(
	declared *manifest.Input,
) *DirectoryInput {
	if declared == nil || declared.Directory == nil {
		return nil
	}
	return &DirectoryInput{Title: declared.Directory.Title, Submit: declared.Directory.Submit}
}

func confirm(
	declared *manifest.Confirm,
) *Confirm {
	if declared == nil {
		return nil
	}
	return &Confirm{
		Title:        declared.Title,
		Body:         declared.Body,
		ConfirmLabel: declared.ConfirmLabel,
		Destructive:  declared.Destructive,
	}
}
