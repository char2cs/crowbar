package spec

import "cmp"

const (
	CatalogAdapterJSONTextSection      = "json_text_section"
	CatalogAdapterJSONInventoryDetails = "json_inventory_text_detail"
)

type CatalogPipelineSpec struct {
	Adapter            string             `yaml:"adapter"`
	Command            []string           `yaml:"command"`
	TextPath           string             `yaml:"text_path"`
	StartMarker        string             `yaml:"start_marker"`
	EndMarker          string             `yaml:"end_marker"`
	ItemPattern        string             `yaml:"item_pattern"`
	RowsPath           string             `yaml:"rows_path"`
	EnabledField       string             `yaml:"enabled_field"`
	IDField            string             `yaml:"id_field"`
	SourcePattern      string             `yaml:"source_pattern"`
	DetailCommand      []string           `yaml:"detail_command"`
	DetailPattern      string             `yaml:"detail_pattern"`
	DetailEmptyPattern string             `yaml:"detail_empty_pattern"`
	DetailItemsGroup   string             `yaml:"detail_items_group"`
	DetailSeparator    string             `yaml:"detail_separator"`
	DetailConcurrency  int                `yaml:"detail_concurrency"`
	Item               CatalogItemMapping `yaml:"item"`
}

func (p *CatalogPipelineSpec) EffectiveDetailConcurrency() int {
	return cmp.Or(p.DetailConcurrency, DefaultCatalogDetailConcurrency)
}
