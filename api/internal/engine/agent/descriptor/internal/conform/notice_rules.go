package conform

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func noticeRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	for index, notice := range descriptor.TerminalNotices {
		if notice.Anchor != "" {
			continue
		}
		findings = append(findings, doc.errorAt("terminal_notices.anchor_missing", fmt.Sprintf("terminal_notices[%d]", index),
			"a notice with no anchor never matches: a turn it ends stays open",
			"declare anchor: the glyph or literal text the banner's own screen row opens with, from a captured screen"))
	}
	return findings
}
