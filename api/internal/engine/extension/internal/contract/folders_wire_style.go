package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	styleTooLarge = "folder style exceeds %d bytes"
	unknownEnum   = "unknown %s %d"
	fontName      = "font"
	titleFromName = "title-from"
)

func modelStyle(
	wired wittypes.Style,
) (
	style folder.Style,
	err error,
) {
	font, err := modelFont(wired.Font)
	if err != nil {
		return folder.Style{}, err
	}
	titleFrom, err := modelTitleFrom(wired.TitleFrom)
	if err != nil {
		return folder.Style{}, err
	}
	style = folder.Style{
		Icon:      wired.Icon,
		TitleFrom: titleFrom,
		Font:      font,
		Label:     wired.Label,
		Subtext:   text(wired.Subtext),
		View:      text(wired.View),
	}
	return style, checkStyleSize(style)
}

func checkStyleSize(
	style folder.Style,
) error {
	size := len(style.Icon) + len(style.Label) + len(style.Subtext) + len(style.View)
	if size > model.MaxFolderStyle {
		return model.Invalid{Reason: fmt.Sprintf(styleTooLarge, model.MaxFolderStyle)}
	}
	return nil
}

func modelFont(
	wired wittypes.Font,
) (
	font folder.Font,
	err error,
) {
	switch wired {
	case wittypes.FontHeading:
		return folder.FontHeading, nil
	case wittypes.FontMono:
		return folder.FontMono, nil
	case wittypes.FontText:
		return folder.FontText, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, fontName, wired)}
}

func modelTitleFrom(
	wired wittypes.TitleFrom,
) (
	titleFrom folder.TitleFrom,
	err error,
) {
	switch wired {
	case wittypes.TitleFromThread:
		return folder.TitleFromThread, nil
	case wittypes.TitleFromLabel:
		return folder.TitleFromLabel, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, titleFromName, wired)}
}

func wireStyle(
	style folder.Style,
) (
	wired wittypes.Style,
) {
	return wittypes.Style{
		Icon:      style.Icon,
		Font:      wireFont(style.Font),
		Label:     style.Label,
		Subtext:   optional(style.Subtext),
		TitleFrom: wireTitleFrom(style.TitleFrom),
		View:      optional(style.View),
	}
}

func wireFont(
	font folder.Font,
) (
	wired wittypes.Font,
) {
	if font == folder.FontMono {
		return wittypes.FontMono
	}
	if font == folder.FontText {
		return wittypes.FontText
	}
	return wittypes.FontHeading
}

func wireTitleFrom(
	titleFrom folder.TitleFrom,
) (
	wired wittypes.TitleFrom,
) {
	if titleFrom == folder.TitleFromLabel {
		return wittypes.TitleFromLabel
	}
	return wittypes.TitleFromThread
}

func text(
	present *string,
) (
	value string,
) {
	if present == nil {
		return ""
	}
	return *present
}
