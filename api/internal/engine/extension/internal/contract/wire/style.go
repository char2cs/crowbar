package wire

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	styleTooLarge = "folder style exceeds %d bytes"
	unknownEnum   = "unknown %s %d"
	fontName      = "font"
	titleFromName = "title-from"
)

func modelStyle(
	wired runtime.Style,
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
		Subtext:   Text(wired.Subtext),
		View:      Text(wired.View),
	}
	return style, checkStyleSize(style)
}

func checkStyleSize(
	style folder.Style,
) error {
	size := len(style.Icon) + len(style.Label) + len(style.Subtext) + len(style.View)
	if size > ceiling.MaxFolderStyle {
		return fault.Invalid{Reason: fmt.Sprintf(styleTooLarge, ceiling.MaxFolderStyle)}
	}
	return nil
}

func modelFont(
	wired runtime.Font,
) (
	font folder.Font,
	err error,
) {
	switch wired {
	case runtime.FontHeading:
		return folder.FontHeading, nil
	case runtime.FontMono:
		return folder.FontMono, nil
	case runtime.FontText:
		return folder.FontText, nil
	}
	return "", fault.Invalid{Reason: fmt.Sprintf(unknownEnum, fontName, wired)}
}

func modelTitleFrom(
	wired runtime.TitleFrom,
) (
	titleFrom folder.TitleFrom,
	err error,
) {
	switch wired {
	case runtime.TitleFromThread:
		return folder.TitleFromThread, nil
	case runtime.TitleFromLabel:
		return folder.TitleFromLabel, nil
	}
	return "", fault.Invalid{Reason: fmt.Sprintf(unknownEnum, titleFromName, wired)}
}

func wireStyle(
	style folder.Style,
) (
	wired runtime.Style,
) {
	return runtime.Style{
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
	wired runtime.Font,
) {
	if font == folder.FontMono {
		return runtime.FontMono
	}
	if font == folder.FontText {
		return runtime.FontText
	}
	return runtime.FontHeading
}

func wireTitleFrom(
	titleFrom folder.TitleFrom,
) (
	wired runtime.TitleFrom,
) {
	if titleFrom == folder.TitleFromLabel {
		return runtime.TitleFromLabel
	}
	return runtime.TitleFromThread
}

func Text(
	present *string,
) (
	value string,
) {
	if present == nil {
		return ""
	}
	return *present
}
