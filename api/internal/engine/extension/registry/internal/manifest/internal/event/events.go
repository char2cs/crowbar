package event

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	eventsDir      = "events/"
	reasonEmitName = "must be %q followed by the event name"
	reasonEventRef = "must not be empty"
)

func CheckEvents(parsed document.Manifest) error {
	events := parsed.Events
	key := func(name string) string { return refuse.Member(refuse.KeyEvents, name) }
	for _, list := range []struct {
		name   string
		values []string
	}{
		{name: "subscribe", values: events.Subscribe},
		{name: "watch-ignore", values: events.WatchIgnore},
	} {
		if err := validateEntries(key(list.name), list.values); err != nil {
			return err
		}
	}
	return validateEmits(parsed, key("emit"))
}

func validateEntries(
	key string,
	values []string,
) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return refuse.Reject(key, reasonEventRef)
		}
	}
	return refuse.Duplicate(key, values)
}

func validateEmits(
	parsed document.Manifest,
	key string,
) error {
	prefix := parsed.ID + "."
	for _, name := range parsed.Events.Emit {
		event, owned := strings.CutPrefix(name, prefix)
		if !owned || !charset.IsToken(event) {
			return refuse.Rejectf(key, reasonEmitName, prefix)
		}
		if err := file.RequireFile(parsed, key, eventsDir+event+file.SchemaSuffix); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, parsed.Events.Emit)
}
