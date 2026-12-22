package model

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
)

func CheckModelManifest(d *spec.Descriptor) error {
	if d.Model == nil || d.Model.Manifest == nil {
		return nil
	}
	man := d.Model.Manifest
	if !strings.HasPrefix(man.URL, "https://") {
		return text.Invalid(d.ID, "model.manifest.url must be an https URL")
	}
	if man.ItemsPath == "" {
		return text.Invalid(d.ID, "model.manifest.items_path is required")
	}
	if man.Item.ID == "" || man.Item.Label == "" {
		return text.Invalid(d.ID, "model.manifest.item requires id and label")
	}
	if man.KeepWhen != nil && man.KeepWhen.Field == "" {
		return text.Invalid(d.ID, "model.manifest.keep_when.field is required")
	}
	bounds := []struct {
		name  string
		value int
		max   int
	}{
		{"timeout_ms", man.TimeoutMS, modelspec.MaxModelManifestTimeoutMS},
		{"ttl_ms", man.TTLMS, modelspec.MaxModelManifestTTLMS},
	}
	for _, b := range bounds {
		if b.value < 0 || b.value > b.max {
			return text.Invalid(d.ID, "model.manifest.%s must be between 0 and %d", b.name, b.max)
		}
	}
	return nil
}
