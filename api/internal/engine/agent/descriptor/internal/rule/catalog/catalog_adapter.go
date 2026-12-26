package catalog

import (
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func CheckCatalogAdapter(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	switch sc.Pipeline.Adapter {
	case catalog.AdapterJSONTextSection:
		return checkTextSection(d)
	case catalog.AdapterJSONInventoryDetails:
		return checkInventoryDetails(d)
	default:
		return text.Invalid(d.ID,
			"presentation.slash_catalog has unsupported adapter %q", sc.Pipeline.Adapter)
	}
}

func checkTextSection(d *spec.Descriptor) error {
	p := d.Presentation.SlashCatalog.Pipeline
	if text.AnyBlank(p.TextPath, p.StartMarker, p.EndMarker, p.ItemPattern) {
		return text.Invalid(d.ID, "json_text_section pipeline is incomplete")
	}
	if strings.Contains(p.TextPath, "..") {
		return text.Invalid(d.ID, "catalog text_path is invalid")
	}
	if err := text.RequireNamedGroup(p.ItemPattern, "name"); err != nil {
		return text.Invalid(d.ID, "catalog item_pattern: %s", err)
	}
	return nil
}

func checkInventoryDetails(d *spec.Descriptor) error {
	p := d.Presentation.SlashCatalog.Pipeline
	if inventoryIncomplete(p) {
		return text.Invalid(d.ID, "json_inventory_text_detail pipeline is incomplete")
	}
	if err := checkDetailCommand(d, p); err != nil {
		return err
	}
	return checkDetailPatterns(d, p)
}

func inventoryIncomplete(p catalog.PipelineSpec) bool {
	if text.AnyBlank(p.RowsPath, p.EnabledField, p.IDField, p.DetailPattern, p.DetailItemsGroup, p.DetailSeparator) {
		return true
	}
	return len(p.DetailCommand) == 0 || text.HasEmptyArg(p.DetailCommand)
}

func checkDetailCommand(
	d *spec.Descriptor,
	p catalog.PipelineSpec,
) error {
	if text.CountTemplate(p.DetailCommand, "{id}") != 1 {
		return text.Invalid(d.ID, "catalog detail_command must place {id} exactly once")
	}
	if strings.ContainsAny(strings.ReplaceAll(strings.Join(p.DetailCommand, ""), "{id}", ""), "{}") {
		return text.Invalid(d.ID, "catalog detail_command has an unsupported template")
	}
	if flag, found := text.Forbidden(p.DetailCommand, d.Spawn.ForbidFlags); found {
		return text.Invalid(d.ID, "catalog detail_command contains forbidden flag %q", flag)
	}
	return nil
}

func checkDetailPatterns(
	d *spec.Descriptor,
	p catalog.PipelineSpec,
) error {
	if err := text.RequireNamedGroup(p.DetailPattern, p.DetailItemsGroup); err != nil {
		return text.Invalid(d.ID, "catalog detail_pattern: %s", err)
	}
	if err := checkDetailEmptyPattern(d.ID, p.DetailEmptyPattern); err != nil {
		return err
	}
	if p.SourcePattern == "" {
		return nil
	}
	if err := text.RequireNamedGroup(p.SourcePattern, "source"); err != nil {
		return text.Invalid(d.ID, "catalog source_pattern: %s", err)
	}
	return nil
}

func checkDetailEmptyPattern(
	id string,
	pattern string,
) error {
	if pattern == "" {
		return nil
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return text.Invalid(id, "catalog detail_empty_pattern: invalid regex: %s", err)
	}
	return nil
}
