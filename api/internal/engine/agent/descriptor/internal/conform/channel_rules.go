package conform

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func channelRules(
	doc document,
	descriptor *spec.Descriptor,
) []Finding {
	return slices.Concat(hooksWiringRules(doc, descriptor), apiTransportRules(doc, descriptor))
}

func hooksWiringRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	unwired := len(descriptor.HooksInjection) == 0 && !wiresHooks(descriptor.ConfigInjection)
	if usesHooks(descriptor) && unwired {
		findings = append(findings, doc.errorAt("hooks.not_wired", "hooks_injection",
			"events arrive over hooks but no process is told where to send them",
			"declare hooks_injection steps that point the CLI's hooks at {hook_url}"))
	}
	for index, step := range descriptor.ConfigInjection {
		if wiresHooks(spec.InjectSteps{step}) {
			findings = append(findings, doc.errorAt("hooks.in_config_injection", fmt.Sprintf("config_injection[%d]", index),
				"hook wiring in config_injection also reaches the api serve process, so events arrive twice",
				"move hook wiring to hooks_injection, which is applied to a PTY only"))
		}
	}
	return findings
}

func apiTransportRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	if !isAPITransport(descriptor) {
		return nil
	}
	api := descriptor.Runtime.API
	if len(api.Serve) == 0 && !endpointDelivery(api.Delivery) {
		findings = append(findings, doc.errorAt("runtime.api_serve", "runtime.api",
			"runtime.transport is api but runtime.api.serve is empty",
			"declare the argv that starts the provider's api serve process"))
	}
	if api.Handshake.Call == "" && api.Delivery != spec.APIDeliveryHTTP {
		findings = append(findings, doc.errorAt("runtime.api_handshake", "runtime.api",
			"runtime.transport is api but runtime.api.handshake names no call: no connection is ever opened",
			"declare runtime.api.handshake: the call that opens the connection, its params, and the notification that follows its answer"))
	}
	return findings
}

func endpointDelivery(delivery string) bool {
	return delivery == spec.APIDeliveryWebsocket || delivery == spec.APIDeliveryHTTP
}

func usesHooks(descriptor *spec.Descriptor) bool {
	for name := range descriptor.Events {
		if eventUsesHooks(descriptor, name) {
			return true
		}
	}
	for _, surface := range descriptor.Surfaces {
		if surface.Channel == spec.ChannelHooks {
			return true
		}
	}
	return false
}

func eventUsesHooks(
	descriptor *spec.Descriptor,
	name string,
) bool {
	return descriptor.TransportFor(name) == string(spec.ChannelHooks) || descriptor.Events[name].Hooks != nil
}

func wiresHooks(steps spec.InjectSteps) bool {
	return slices.ContainsFunc(steps, stepWiresHooks)
}

func stepWiresHooks(step spec.InjectStep) bool {
	for _, value := range step.Args {
		if text, isText := value.(string); isText && firstHookCommand(text) >= 0 {
			return true
		}
	}
	return false
}
