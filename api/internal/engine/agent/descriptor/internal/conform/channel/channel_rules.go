package channel

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/safety"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func Rules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) []report.Finding {
	return slices.Concat(hooksWiringRules(doc, descriptor), apiTransportRules(doc, descriptor))
}

func hooksWiringRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	unwired := len(descriptor.HooksInjection) == 0 && !wiresHooks(descriptor.ConfigInjection)
	if usesHooks(descriptor) && unwired {
		findings = append(findings, doc.ErrorAt("hooks.not_wired", "hooks_injection",
			"events arrive over hooks but no process is told where to send them",
			"declare hooks_injection steps that point the CLI's hooks at {hook_url}"))
	}
	for index, step := range descriptor.ConfigInjection {
		if wiresHooks(inject.Steps{step}) {
			findings = append(findings, doc.ErrorAt("hooks.in_config_injection", fmt.Sprintf("config_injection[%d]", index),
				"hook wiring in config_injection also reaches the api serve process, so events arrive twice",
				"move hook wiring to hooks_injection, which is applied to a PTY only"))
		}
	}
	return findings
}

func apiTransportRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	if !IsAPITransport(descriptor) {
		return nil
	}
	apiSpec := descriptor.Runtime.API
	if len(apiSpec.Serve) == 0 && !endpointDelivery(apiSpec.Delivery) {
		findings = append(findings, doc.ErrorAt("runtime.api_serve", "runtime.api",
			"runtime.transport is api but runtime.api.serve is empty",
			"declare the argv that starts the provider's api serve process"))
	}
	if apiSpec.Handshake.Call == "" && apiSpec.Delivery != api.DeliveryHTTP {
		findings = append(findings, doc.ErrorAt("runtime.api_handshake", "runtime.api",
			"runtime.transport is api but runtime.api.handshake names no call: no connection is ever opened",
			"declare runtime.api.handshake: the call that opens the connection, its params, and the notification that follows its answer"))
	}
	return findings
}

func endpointDelivery(delivery string) bool {
	return delivery == api.DeliveryWebsocket || delivery == api.DeliveryHTTP
}

func usesHooks(descriptor *spec.Descriptor) bool {
	for name := range descriptor.Events {
		if eventUsesHooks(descriptor, name) {
			return true
		}
	}
	for _, surface := range descriptor.Surfaces {
		if surface.Channel == wire.ChannelHooks {
			return true
		}
	}
	return false
}

func eventUsesHooks(
	descriptor *spec.Descriptor,
	name string,
) bool {
	return descriptor.TransportFor(name) == string(wire.ChannelHooks) || descriptor.Events[name].Hooks != nil
}

func wiresHooks(steps inject.Steps) bool {
	return slices.ContainsFunc(steps, stepWiresHooks)
}

func stepWiresHooks(step inject.Step) bool {
	for _, value := range step.Args {
		if text, isText := value.(string); isText && safety.FirstHookCommand(text) >= 0 {
			return true
		}
	}
	return false
}
