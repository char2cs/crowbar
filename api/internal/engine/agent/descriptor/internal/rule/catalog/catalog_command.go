package catalog

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckCatalogCommand(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	cmd := sc.Pipeline.Command
	if len(cmd) == 0 || text.HasEmptyArg(cmd) {
		return text.Invalid(d.ID,
			"presentation.slash_catalog.pipeline.command must be fixed non-empty argv")
	}
	if strings.ContainsAny(strings.Join(cmd, ""), "{}") {
		return text.Invalid(d.ID, "presentation.slash_catalog.pipeline.command must be fixed argv")
	}
	if flag, found := text.Forbidden(cmd, d.Spawn.ForbidFlags); found {
		return text.Invalid(d.ID, "catalog command contains forbidden flag %q", flag)
	}
	return nil
}
