package trigger

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	eventsDir      = "events/"
	reasonEmitName = "must be %q followed by the event name"
	reasonEventRef = "must not be empty"
	reasonInternal = "%q is internal to Crowbar"
)

type Events struct {
	Subscribe   []string `yaml:"subscribe"`
	WatchIgnore []string `yaml:"watch-ignore"`
	Emit        []string `yaml:"emit"`
}

func CheckEvents(
	extensionID string,
	listing check.Listing,
	events Events,
) error {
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
	if err := validateSubscriptions(key("subscribe"), events.Subscribe); err != nil {
		return err
	}
	return validateEmits(extensionID, listing, key("emit"), events.Emit)
}

func validateSubscriptions(
	key string,
	subscribed []string,
) error {
	for _, name := range subscribed {
		if event.Name(name).IsInternal() {
			return refuse.Rejectf(key, reasonInternal, name)
		}
	}
	return nil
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
	extensionID string,
	listing check.Listing,
	key string,
	emitted []string,
) error {
	prefix := extensionID + "."
	for _, name := range emitted {
		local, owned := strings.CutPrefix(name, prefix)
		if !owned || !check.IsToken(local) {
			return refuse.Rejectf(key, reasonEmitName, prefix)
		}
		if err := check.RequireFile(listing, key, eventsDir+local+check.SchemaSuffix); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, emitted)
}
