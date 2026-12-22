package parse

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
)

const outboundDirection = "out"

func checkEvent(
	vocabulary vocabulary.Set,
	providerID string,
	name string,
	e event.Spec,
) error {
	if err := checkChannelSplit(providerID, name, e); err != nil {
		return err
	}
	eventRule := vocabulary.Events[name]
	if err := checkDirection(providerID, name, e, eventRule); err != nil {
		return err
	}
	return checkReplies(providerID, name, e, eventRule)
}

func checkDirection(
	providerID string,
	name string,
	e event.Spec,
	eventRule vocabulary.EventRule,
) error {
	wire, direction := e.AnyWireEvent()
	if wire.Empty() {
		if !hasSteps(e) {
			return fmt.Errorf(
				"descriptor: %s: event %q declares no in:, out:, ask:, or fresh:/resume:/action: — it names nothing",
				providerID, name,
			)
		}
		direction = outboundDirection
	}
	if direction != eventRule.Direction {
		return fmt.Errorf(
			"descriptor: %s: event %q is declared with %s: but the vocabulary says it is %s",
			providerID, name, direction, eventRule.Direction,
		)
	}
	return nil
}

func checkReplies(
	providerID string,
	name string,
	e event.Spec,
	eventRule vocabulary.EventRule,
) error {
	for _, got := range slices.Sorted(maps.Keys(e.Reply)) {
		if !slices.Contains(eventRule.Replies, got) {
			return fmt.Errorf(
				"descriptor: %s: event %q declares no reply %q (accepts: %s)",
				providerID, name, got, strings.Join(eventRule.Replies, ", "),
			)
		}
	}
	return nil
}
