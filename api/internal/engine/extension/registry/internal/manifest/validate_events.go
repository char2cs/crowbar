package manifest

import (
	"strings"
)

const (
	eventsDir      = "events/"
	reasonEmitName = "must be %q followed by the event name"
	reasonEventRef = "must not be empty"
)

func validateEvents(parsed Manifest) error {
	events := parsed.Events
	key := func(name string) string { return member(keyEvents, name) }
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
			return reject(key, reasonEventRef)
		}
	}
	return rejectDuplicate(key, values)
}

func validateEmits(
	parsed Manifest,
	key string,
) error {
	prefix := parsed.ID + "."
	for _, name := range parsed.Events.Emit {
		event, owned := strings.CutPrefix(name, prefix)
		if !owned || !isToken(event) {
			return rejectf(key, reasonEmitName, prefix)
		}
		if err := requireFile(parsed, key, eventsDir+event+schemaSuffix); err != nil {
			return err
		}
	}
	return rejectDuplicate(key, parsed.Events.Emit)
}
