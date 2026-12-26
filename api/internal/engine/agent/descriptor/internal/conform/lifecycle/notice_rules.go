package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func NoticeRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	for index, notice := range descriptor.TerminalNotices {
		if notice.Anchor != "" {
			continue
		}
		findings = append(findings, doc.ErrorAt("terminal_notices.anchor_missing", fmt.Sprintf("terminal_notices[%d]", index),
			"a notice with no anchor never matches: a turn it ends stays open",
			"declare anchor: the glyph or literal text the banner's own screen row opens with, from a captured screen"))
	}
	return findings
}
