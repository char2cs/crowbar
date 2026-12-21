package termscreen

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const maxNoticeRows = 8

func MatchTerminalNotice(
	d *descriptor.Descriptor,
	screen string,
) (
	notice provider.TerminalNotice,
	matched bool,
) {
	if d == nil || screen == "" {
		return provider.TerminalNotice{}, false
	}
	rows := strings.Split(screen, "\n")
	for _, declared := range d.TerminalNotices {
		text, anchoredHere := anchoredNotice(rows, declared.Anchor, squeeze(declared.Needle))
		if anchoredHere {
			return provider.TerminalNotice{
				Kind:     declared.Kind,
				Needle:   declared.Needle,
				Text:     text,
				EndsTurn: declared.EndsTurn,
			}, true
		}
	}
	return provider.TerminalNotice{}, false
}

func anchoredNotice(
	rows []string,
	anchor string,
	needle string,
) (
	text string,
	found bool,
) {
	if anchor == "" || needle == "" {
		return "", false
	}
	for index, row := range rows {
		if !strings.HasPrefix(row, anchor) {
			continue
		}
		captured := captureNotice(rows, index)
		if strings.HasPrefix(squeeze(strings.TrimPrefix(captured, anchor)), needle) {
			return captured, true
		}
	}
	return "", false
}

func captureNotice(
	rows []string,
	start int,
) string {
	parts := make([]string, 0, maxNoticeRows)
	for index := start; index < len(rows) && len(parts) < maxNoticeRows; index++ {
		row := strings.TrimSpace(rows[index])
		if row == "" {
			break
		}
		parts = append(parts, row)
	}
	return strings.Join(parts, " ")
}
