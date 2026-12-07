package rule

import (
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkCatalogAdapter(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	switch sc.Pipeline.Adapter {
	case spec.CatalogAdapterJSONTextSection:
		return checkTextSection(d)
	case spec.CatalogAdapterJSONInventoryDetails:
		return checkInventoryDetails(d)
	default:
		return invalid(d.ID,
			"presentation.slash_catalog has unsupported adapter %q", sc.Pipeline.Adapter)
	}
}

func checkTextSection(d *spec.Descriptor) error {
	p := d.Presentation.SlashCatalog.Pipeline
	if anyBlank(p.TextPath, p.StartMarker, p.EndMarker, p.ItemPattern) {
		return invalid(d.ID, "json_text_section pipeline is incomplete")
	}
	if strings.Contains(p.TextPath, "..") {
		return invalid(d.ID, "catalog text_path is invalid")
	}
	if err := requireNamedGroup(p.ItemPattern, "name"); err != nil {
		return invalid(d.ID, "catalog item_pattern: %s", err)
	}
	return nil
}

func checkInventoryDetails(d *spec.Descriptor) error {
	p := d.Presentation.SlashCatalog.Pipeline
	if inventoryIncomplete(p) {
		return invalid(d.ID, "json_inventory_text_detail pipeline is incomplete")
	}
	if err := checkDetailCommand(d, p); err != nil {
		return err
	}
	return checkDetailPatterns(d, p)
}

func inventoryIncomplete(p spec.CatalogPipelineSpec) bool {
	if anyBlank(p.RowsPath, p.EnabledField, p.IDField, p.DetailPattern, p.DetailItemsGroup, p.DetailSeparator) {
		return true
	}
	return len(p.DetailCommand) == 0 || hasEmptyArg(p.DetailCommand)
}

func checkDetailCommand(
	d *spec.Descriptor,
	p spec.CatalogPipelineSpec,
) error {
	if countTemplate(p.DetailCommand, "{id}") != 1 {
		return invalid(d.ID, "catalog detail_command must place {id} exactly once")
	}
	if strings.ContainsAny(strings.ReplaceAll(strings.Join(p.DetailCommand, ""), "{id}", ""), "{}") {
		return invalid(d.ID, "catalog detail_command has an unsupported template")
	}
	if flag, found := forbidden(p.DetailCommand, d.Spawn.ForbidFlags); found {
		return invalid(d.ID, "catalog detail_command contains forbidden flag %q", flag)
	}
	return nil
}

func checkDetailPatterns(
	d *spec.Descriptor,
	p spec.CatalogPipelineSpec,
) error {
	if err := requireNamedGroup(p.DetailPattern, p.DetailItemsGroup); err != nil {
		return invalid(d.ID, "catalog detail_pattern: %s", err)
	}
	if err := checkDetailEmptyPattern(d.ID, p.DetailEmptyPattern); err != nil {
		return err
	}
	if p.SourcePattern == "" {
		return nil
	}
	if err := requireNamedGroup(p.SourcePattern, "source"); err != nil {
		return invalid(d.ID, "catalog source_pattern: %s", err)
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
		return invalid(id, "catalog detail_empty_pattern: invalid regex: %s", err)
	}
	return nil
}
