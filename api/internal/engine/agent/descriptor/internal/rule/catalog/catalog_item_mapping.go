package catalog

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckCatalogItemMapping(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	item := sc.Pipeline.Item
	if item.Label == "" || item.InsertText == "" {
		return text.Invalid(d.ID, "catalog item mapping requires label and insert_text")
	}
	fields := []struct{ name, value string }{
		{"label", item.Label},
		{"description", item.Description},
		{"insert_text", item.InsertText},
		{"source", item.Source},
	}
	for _, f := range fields {
		if hasUnknownItemTemplate(f.value) {
			return text.Invalid(d.ID, "catalog item.%s has an unsupported template", f.name)
		}
	}
	return nil
}

func hasUnknownItemTemplate(value string) bool {
	known := strings.NewReplacer("{name}", "", "{description}", "", "{source}", "", "{id}", "")
	return strings.ContainsAny(known.Replace(value), "{}")
}
