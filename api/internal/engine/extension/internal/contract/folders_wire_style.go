package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	styleTooLarge = "folder style exceeds %d bytes"
	unknownEnum   = "unknown %s %d"
	fontName      = "font"
	titleFromName = "title-from"
)

func modelStyle(
	wired wit.Style,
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
	wired wit.Font,
) (
	font folder.Font,
	err error,
) {
	switch wired {
	case wit.FontHeading:
		return folder.FontHeading, nil
	case wit.FontMono:
		return folder.FontMono, nil
	case wit.FontText:
		return folder.FontText, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, fontName, wired)}
}

func modelTitleFrom(
	wired wit.TitleFrom,
) (
	titleFrom folder.TitleFrom,
	err error,
) {
	switch wired {
	case wit.TitleFromThread:
		return folder.TitleFromThread, nil
	case wit.TitleFromLabel:
		return folder.TitleFromLabel, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, titleFromName, wired)}
}

func wireStyle(
	style folder.Style,
) (
	wired wit.Style,
) {
	return wit.Style{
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
	wired wit.Font,
) {
	if font == folder.FontMono {
		return wit.FontMono
	}
	if font == folder.FontText {
		return wit.FontText
	}
	return wit.FontHeading
}

func wireTitleFrom(
	titleFrom folder.TitleFrom,
) (
	wired wit.TitleFrom,
) {
	if titleFrom == folder.TitleFromLabel {
		return wit.TitleFromLabel
	}
	return wit.TitleFromThread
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
