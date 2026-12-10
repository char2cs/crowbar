package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func action(
	declared manifest.Action,
) contribution.Action {
	return contribution.Action{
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
		Opens:     opens(declared.Opens),
		Confirm:   confirm(declared.Confirm),
	}
}

func directoryInput(
	declared *manifest.Input,
) *contribution.DirectoryInput {
	if declared == nil || declared.Directory == nil {
		return nil
	}
	return &contribution.DirectoryInput{Title: declared.Directory.Title, Submit: declared.Directory.Submit}
}

func confirm(
	declared *manifest.Confirm,
) *contribution.Confirm {
	if declared == nil {
		return nil
	}
	return &contribution.Confirm{
		Title:        declared.Title,
		Body:         declared.Body,
		ConfirmLabel: declared.ConfirmLabel,
		Destructive:  declared.Destructive,
	}
}
