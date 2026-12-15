package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

func encodeSpec(spec Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    lift.SomeText[types.FolderKey](spec.Parent),
		Path:      lift.Some(spec.Path),
		Style:     encodeStyle(spec.Style),
		State:     encodeState(spec.State),
		ForThread: lift.Some(spec.ForThread),
	}
}

func encodeStyle(style Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      encodeFont(style.Font),
		Label:     style.Label,
		Subtext:   lift.Some(style.Subtext),
		TitleFrom: encodeTitleFrom(style.TitleFrom),
		View:      lift.Some(style.View),
	}
}

func encodeFont(font Font) types.Font {
	switch font {
	case FontHeading:
		return types.FontHeading
	case FontMono:
		return types.FontMono
	}
	return types.FontText
}

func encodeTitleFrom(source TitleFrom) types.TitleFrom {
	if source == TitleFromThread {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func encodeState(state State) types.FolderState {
	switch state.Phase {
	case PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
