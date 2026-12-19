package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	styleTooLarge = "folder appearance exceeds %d bytes"
	unknownEnum   = "unknown %s %d"
	fontName      = "font"
	titleFromName = "title-from"
)

func modelStyle(
	wired runtime.Style,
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
		Subtext:   text(wired.Subtext),
		View:      text(wired.View),
	}
	return appearance, checkStyleSize(appearance)
}

func checkStyleSize(
	appearance style.Style,
) error {
	size := len(appearance.Icon) + len(appearance.Label) + len(appearance.Subtext) + len(appearance.View)
	if size > model.MaxFolderStyle {
		return model.Invalid{Reason: fmt.Sprintf(styleTooLarge, model.MaxFolderStyle)}
	}
	return nil
}

func modelFont(
	wired runtime.Font,
) (
	font style.Font,
	err error,
) {
	switch wired {
	case runtime.FontHeading:
		return style.FontHeading, nil
	case runtime.FontMono:
		return style.FontMono, nil
	case runtime.FontText:
		return style.FontText, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, fontName, wired)}
}

func modelTitleFrom(
	wired runtime.TitleFrom,
) (
	titleFrom style.TitleFrom,
	err error,
) {
	switch wired {
	case runtime.TitleFromThread:
		return style.TitleFromThread, nil
	case runtime.TitleFromLabel:
		return style.TitleFromLabel, nil
	}
	return "", model.Invalid{Reason: fmt.Sprintf(unknownEnum, titleFromName, wired)}
}

func wireStyle(
	appearance style.Style,
) (
	wired runtime.Style,
) {
	return runtime.Style{
		Icon:      appearance.Icon,
		Font:      wireFont(appearance.Font),
		Label:     appearance.Label,
		Subtext:   optional(appearance.Subtext),
		TitleFrom: wireTitleFrom(appearance.TitleFrom),
		View:      optional(appearance.View),
	}
}

func wireFont(
	font style.Font,
) (
	wired runtime.Font,
) {
	if font == style.FontMono {
		return runtime.FontMono
	}
	if font == style.FontText {
		return runtime.FontText
	}
	return runtime.FontHeading
}

func wireTitleFrom(
	titleFrom style.TitleFrom,
) (
	wired runtime.TitleFrom,
) {
	if titleFrom == style.TitleFromLabel {
		return runtime.TitleFromLabel
	}
	return runtime.TitleFromThread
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
