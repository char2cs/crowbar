package codec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func EncodeSpec(spec spec.Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    wit.SomeText[types.FolderKey](spec.Parent),
		Path:      wit.Some(spec.Path),
		Style:     encodeStyle(spec.Style),
		State:     encodeState(spec.State),
		ForThread: wit.Some(spec.ForThread),
	}
}

func encodeStyle(style style.Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      encodeFont(style.Font),
		Label:     style.Label,
		Subtext:   wit.Some(style.Subtext),
		TitleFrom: encodeTitleFrom(style.TitleFrom),
		View:      wit.Some(style.View),
	}
}

func encodeFont(font style.Font) types.Font {
	switch font {
	case style.FontHeading:
		return types.FontHeading
	case style.FontMono:
		return types.FontMono
	}
	return types.FontText
}

func encodeTitleFrom(source style.TitleFrom) types.TitleFrom {
	if source == style.TitleFromThread {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func encodeState(state spec.State) types.FolderState {
	switch state.Phase {
	case spec.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case spec.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
