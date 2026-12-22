package folderwire

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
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
	appearance style.Style,
	err error,
) {
	font, err := modelFont(wired.Font)
	if err != nil {
		return style.Style{}, err
	}
	titleFrom, err := modelTitleFrom(wired.TitleFrom)
	if err != nil {
		return style.Style{}, err
	}
	appearance = style.Style{
		Icon:      wired.Icon,
		TitleFrom: titleFrom,
		Font:      font,
		Label:     wired.Label,
		Subtext:   scope.Text(wired.Subtext),
		View:      scope.Text(wired.View),
	}
	return appearance, checkStyleSize(appearance)
}

func checkStyleSize(
	appearance style.Style,
) error {
	size := len(appearance.Icon) + len(appearance.Label) + len(appearance.Subtext) + len(appearance.View)
	if size > quota.MaxFolderStyle {
		return fault.Invalid{Reason: fmt.Sprintf(styleTooLarge, quota.MaxFolderStyle)}
	}
	return nil
}

func modelFont(
	wired wittypes.Font,
) (
	font style.Font,
	err error,
) {
	switch wired {
	case wittypes.FontHeading:
		return style.FontHeading, nil
	case wittypes.FontMono:
		return style.FontMono, nil
	case wittypes.FontText:
		return style.FontText, nil
	}
	return "", fault.Invalid{Reason: fmt.Sprintf(unknownEnum, fontName, wired)}
}

func modelTitleFrom(
	wired wittypes.TitleFrom,
) (
	titleFrom style.TitleFrom,
	err error,
) {
	switch wired {
	case wittypes.TitleFromThread:
		return style.TitleFromThread, nil
	case wittypes.TitleFromLabel:
		return style.TitleFromLabel, nil
	}
	return "", fault.Invalid{Reason: fmt.Sprintf(unknownEnum, titleFromName, wired)}
}

func wireStyle(
	appearance style.Style,
) (
	wired wittypes.Style,
) {
	return wittypes.Style{
		Icon:      appearance.Icon,
		Font:      wireFont(appearance.Font),
		Label:     appearance.Label,
		Subtext:   scope.Optional(appearance.Subtext),
		TitleFrom: wireTitleFrom(appearance.TitleFrom),
		View:      scope.Optional(appearance.View),
	}
}

func wireFont(
	font style.Font,
) (
	wired wittypes.Font,
) {
	if font == style.FontMono {
		return wittypes.FontMono
	}
	if font == style.FontText {
		return wittypes.FontText
	}
	return wittypes.FontHeading
}

func wireTitleFrom(
	titleFrom style.TitleFrom,
) (
	wired wittypes.TitleFrom,
) {
	if titleFrom == style.TitleFromLabel {
		return wittypes.TitleFromLabel
	}
	return wittypes.TitleFromThread
}
