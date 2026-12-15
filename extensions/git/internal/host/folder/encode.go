package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func encodeSpec(spec Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    someKey(spec.Parent),
		Path:      some(spec.Path),
		Style:     encodeStyle(spec.Style),
		State:     encodeState(spec.State),
		ForThread: some(spec.ForThread),
	}
}

func encodeStyle(style Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      encodeFont(style.Font),
		Label:     style.Label,
		Subtext:   some(style.Subtext),
		TitleFrom: encodeTitleFrom(style.TitleFrom),
		View:      some(style.View),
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

func some[T any](value *T) cm.Option[T] {
	if value == nil {
		return cm.None[T]()
	}
	return cm.Some(*value)
}

func someKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}
