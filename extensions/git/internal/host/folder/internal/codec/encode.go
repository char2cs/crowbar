package codec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

func EncodeSpec(folderSpec spec.Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   folderSpec.SpaceID,
		Key:       types.FolderKey(folderSpec.Key),
		Parent:    host.SomeText[types.FolderKey](folderSpec.Parent),
		Path:      host.Some(folderSpec.Path),
		Style:     encodeStyle(folderSpec.Style),
		State:     encodeState(folderSpec.State),
		ForThread: host.Some(folderSpec.ForThread),
	}
}

func encodeStyle(folderStyle style.Style) types.Style {
	return types.Style{
		Icon:      folderStyle.Icon,
		Font:      encodeFont(folderStyle.Font),
		Label:     folderStyle.Label,
		Subtext:   host.Some(folderStyle.Subtext),
		TitleFrom: encodeTitleFrom(folderStyle.TitleFrom),
		View:      host.Some(folderStyle.View),
	}
}

func encodeFont(font style.Font) types.Font {
	switch font {
	case style.FontHeading:
		return types.FontHeading
	case style.FontMono:
		return types.FontMono
	case style.FontText:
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
	case spec.PhaseReady:
	case spec.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case spec.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
