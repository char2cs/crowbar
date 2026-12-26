package model

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
)

func CheckModelDiscover(d *spec.Descriptor) error {
	if d.Model == nil || d.Model.Discover == nil {
		return nil
	}
	disc := d.Model.Discover
	if err := checkDiscoverCommand(d, disc); err != nil {
		return err
	}
	if err := checkDiscoverMapping(d, disc); err != nil {
		return err
	}
	return checkDiscoverBounds(d, disc)
}

func checkDiscoverAPI(
	d *spec.Descriptor,
	disc *discover.ModelDiscoverSpec,
) error {
	if len(disc.Command) > 0 {
		return text.Invalid(d.ID, "model.discover takes exactly one of command or api")
	}
	if disc.API.Call == "" {
		return text.Invalid(d.ID, "model.discover.api.call is required")
	}
	if d.Runtime.API.Delivery != api.DeliveryWebsocket {
		return text.Invalid(d.ID, "model.discover.api needs websocket delivery")
	}
	if len(d.Runtime.API.Connect) == 0 && d.Runtime.API.StaticURL == "" {
		return text.Invalid(d.ID, "model.discover.api needs runtime.api.connect or static_url")
	}
	if strings.ContainsAny(strings.Join(d.Runtime.API.Connect, ""), "{}") {
		return text.Invalid(d.ID, "model.discover.api needs a fixed connect argv")
	}
	return nil
}

func checkDiscoverCommand(
	d *spec.Descriptor,
	disc *discover.ModelDiscoverSpec,
) error {
	if disc.API != nil {
		return checkDiscoverAPI(d, disc)
	}
	if len(disc.Command) == 0 || text.HasEmptyArg(disc.Command) {
		return text.Invalid(d.ID, "model.discover.command must be fixed non-empty argv")
	}
	if strings.ContainsAny(strings.Join(disc.Command, ""), "{}") {
		return text.Invalid(d.ID, "model.discover.command must be fixed argv")
	}
	if flag, found := text.Forbidden(disc.Command, d.Spawn.ForbidFlags); found {
		return text.Invalid(d.ID, "model.discover.command contains forbidden flag %q", flag)
	}
	return nil
}

func checkDiscoverMapping(
	d *spec.Descriptor,
	disc *discover.ModelDiscoverSpec,
) error {
	if disc.Adapter != discover.ModelDiscoverAdapterJSON {
		return text.Invalid(d.ID, "model.discover has unsupported adapter %q", disc.Adapter)
	}
	if disc.ItemsPath == "" {
		return text.Invalid(d.ID, "model.discover.items_path is required")
	}
	if disc.Item.ID == "" || disc.Item.Label == "" {
		return text.Invalid(d.ID, "model.discover.item requires id and label")
	}
	if disc.KeepWhen != nil && disc.KeepWhen.Field == "" {
		return text.Invalid(d.ID, "model.discover.keep_when.field is required")
	}
	if disc.DefaultWhen != nil && disc.DefaultWhen.Field == "" {
		return text.Invalid(d.ID, "model.discover.default_when.field is required")
	}
	if disc.CurrentID != "" && disc.DefaultWhen != nil {
		return text.Invalid(d.ID, "model.discover.current_id and default_when are exclusive")
	}
	return nil
}

func checkDiscoverBounds(
	d *spec.Descriptor,
	disc *discover.ModelDiscoverSpec,
) error {
	bounds := []struct {
		name  string
		value int
		max   int
	}{
		{"timeout_ms", disc.TimeoutMS, discover.MaxModelDiscoverTimeoutMS},
		{"max_stdout_bytes", disc.MaxStdoutBytes, discover.MaxModelDiscoverMaxStdoutBytes},
	}
	for _, b := range bounds {
		if b.value < 0 || b.value > b.max {
			return text.Invalid(d.ID, "model.discover.%s must be between 0 and %d", b.name, b.max)
		}
	}
	return nil
}
