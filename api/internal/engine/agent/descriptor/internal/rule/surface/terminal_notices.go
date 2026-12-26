package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
)

func CheckTerminalNotices(d *spec.Descriptor) error {
	for i, n := range d.TerminalNotices {
		if !text.HasContent(n.Needle) {
			return text.Invalid(d.ID, "terminal_notices[%d]: needle must contain letters or digits", i)
		}
		if n.Kind == "" {
			return text.Invalid(d.ID, "terminal_notices[%d]: kind is required", i)
		}
		if !terminal.KnownNoticeKind(n.Kind) {
			return text.Invalid(d.ID, "terminal_notices[%d]: unknown kind %q", i, n.Kind)
		}
	}
	return nil
}
