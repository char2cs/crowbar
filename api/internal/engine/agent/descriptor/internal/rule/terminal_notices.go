package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkTerminalNotices(d *spec.Descriptor) error {
	for i, n := range d.TerminalNotices {
		if !hasContent(n.Needle) {
			return invalid(d.ID, "terminal_notices[%d]: needle must contain letters or digits", i)
		}
		if n.Kind == "" {
			return invalid(d.ID, "terminal_notices[%d]: kind is required", i)
		}
		if !spec.KnownTerminalNoticeKind(n.Kind) {
			return invalid(d.ID, "terminal_notices[%d]: unknown kind %q", i, n.Kind)
		}
	}
	return nil
}
