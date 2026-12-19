package style

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
)

type TitleFrom string

const (
	TitleFromThread TitleFrom = "thread"
	TitleFromLabel  TitleFrom = "label"
)

func ParseTitleFrom(
	raw string,
) (
	titleFrom TitleFrom,
	err error,
) {
	switch parsed := TitleFrom(raw); parsed {
	case TitleFromThread, TitleFromLabel:
		return parsed, nil
	default:
		return "", refusal.Invalid("title-from", fmt.Sprintf("title-from %q is not thread or label", raw))
	}
}
