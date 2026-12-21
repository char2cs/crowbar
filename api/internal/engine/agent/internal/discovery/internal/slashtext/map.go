package slashtext

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashrow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	itemIDHashBytes  = 8
	itemKeySeparator = "\x00"
	truncatedWarning = "Catalog results were truncated to the safe item limit."
)

func MapItems(
	candidates []slashrow.Candidate,
	mapping descriptor.CatalogItemMapping,
	maxItems int,
) (
	items []slash.CatalogItem,
	warnings []string,
) {
	items = make([]slash.CatalogItem, 0, min(len(candidates), maxItems))
	seen := make(map[string]struct{}, len(candidates))
	truncated := false
	for _, c := range candidates {
		item, ok := renderItem(c, mapping)
		if !ok {
			continue
		}
		key := item.Source + itemKeySeparator + item.InsertText
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		if len(items) == maxItems {
			truncated = true
			continue
		}
		item.ID = itemID(key)
		items = append(items, item)
	}
	if truncated {
		return items, []string{truncatedWarning}
	}
	return items, nil
}

func itemID(key string) string {
	hash := sha256.Sum256([]byte(key))
	return slash.CatalogItemKindSkill + "-" + hex.EncodeToString(hash[:itemIDHashBytes])
}

func renderItem(
	c slashrow.Candidate,
	mapping descriptor.CatalogItemMapping,
) (
	item slash.CatalogItem,
	ok bool,
) {
	vars := map[string]string{
		"name":        redact(c.Name),
		"description": redact(c.Description),
		"source":      NormalizeSource(c.Source),
		"id":          NormalizeSource(c.ID),
	}
	label := truncateRunes(StripControls(expand(mapping.Label, vars)), maxLabelRunes)
	description := redact(TruncateBytes(StripControls(expand(mapping.Description, vars)), maxDescriptionByte))
	insertText := TruncateBytes(StripComposerControls(expand(mapping.InsertText, vars)), maxInsertTextByte)
	source := truncateRunes(NormalizeSource(expand(mapping.Source, vars)), maxSourceRunes)
	if label == "" || insertText == "" {
		return slash.CatalogItem{}, false
	}
	return slash.CatalogItem{
		Kind:        slash.CatalogItemKindSkill,
		Label:       label,
		Description: description,
		InsertText:  insertText,
		Source:      source,
	}, true
}

func expand(
	template string,
	vars map[string]string,
) string {
	return strings.NewReplacer(
		"{name}", vars["name"],
		"{description}", vars["description"],
		"{source}", vars["source"],
		"{id}", vars["id"],
	).Replace(template)
}
