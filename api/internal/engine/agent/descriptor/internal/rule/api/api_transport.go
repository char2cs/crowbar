package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
)

func CheckAPITransport(d *spec.Descriptor) error {
	apiSpec := d.Runtime.API
	if err := checkRemember(d); err != nil {
		return err
	}
	if declaresNoAPI(apiSpec) {
		return nil
	}
	switch apiSpec.Delivery {
	case api.DeliveryWebsocket:
		return checkWebsocket(d)
	case api.DeliveryHTTP:
		return checkHTTP(d)
	case api.DeliveryStdio:
		return checkStdio(d)
	}
	if len(apiSpec.Serve) == 0 {
		return nil
	}
	return text.Invalid(d.ID, "runtime.api.delivery must be stdio, websocket or http, got %q", apiSpec.Delivery)
}

func declaresNoAPI(apiSpec api.Spec) bool {
	if len(apiSpec.Serve) > 0 || apiSpec.Delivery != "" {
		return false
	}
	if apiSpec.Format != "" {
		return false
	}
	return len(apiSpec.Connect) == 0 && apiSpec.StaticURL == ""
}

func checkStdio(d *spec.Descriptor) error {
	apiSpec := d.Runtime.API
	if len(apiSpec.Serve) == 0 {
		return text.Invalid(d.ID, "runtime.api.delivery stdio requires runtime.api.serve")
	}
	if apiSpec.Format != api.FormatNDJSON {
		return text.Invalid(d.ID, "runtime.api.format must be %q, got %q", api.FormatNDJSON, apiSpec.Format)
	}
	return nil
}

func checkEndpoint(
	d *spec.Descriptor,
	format string,
) error {
	apiSpec := d.Runtime.API
	if len(apiSpec.Serve) > 0 {
		return text.Invalid(d.ID, "runtime.api.serve is only for delivery stdio, not %q", apiSpec.Delivery)
	}
	if apiSpec.Format != format {
		return text.Invalid(d.ID, "runtime.api.format must be %q, got %q", format, apiSpec.Format)
	}
	return checkConnect(d)
}

func checkWebsocket(d *spec.Descriptor) error {
	if err := checkEndpoint(d, api.FormatJSONRPCText); err != nil {
		return err
	}
	if hasHTTPOnlyFields(d.Runtime.API) {
		return text.Invalid(d.ID, "runtime.api auth, requests and stream are only for delivery http")
	}
	return nil
}

func hasHTTPOnlyFields(apiSpec api.Spec) bool {
	if apiSpec.Auth != (api.AuthSpec{}) || len(apiSpec.Requests) > 0 {
		return true
	}
	return apiSpec.Stream.Path != ""
}

func checkConnect(d *spec.Descriptor) error {
	apiSpec := d.Runtime.API
	if len(apiSpec.Connect) == 0 && apiSpec.StaticURL == "" {
		return text.Invalid(d.ID, "runtime.api needs connect or static_url to name an endpoint")
	}
	if len(apiSpec.Connect) > 0 && apiSpec.StaticURL != "" {
		return text.Invalid(d.ID, "runtime.api.connect and static_url are exclusive")
	}
	if len(apiSpec.Connect) > 0 && connectArgvBroken(apiSpec) {
		return text.Invalid(d.ID, "runtime.api.connect needs non-empty argv and connect_map.url")
	}
	if len(apiSpec.Connect) == 0 && connectMapSet(apiSpec) {
		return text.Invalid(d.ID, "runtime.api.connect_map has no connect output to read")
	}
	return checkConnectHeaders(d)
}

func connectArgvBroken(apiSpec api.Spec) bool {
	return text.HasEmptyArg(apiSpec.Connect) || apiSpec.ConnectMap.URL == ""
}

func connectMapSet(apiSpec api.Spec) bool {
	if apiSpec.ConnectMap.URL != "" || apiSpec.ConnectMap.Protocols != "" {
		return true
	}
	return apiSpec.ConnectMap.Credential != "" || len(apiSpec.ConnectMap.Headers) > 0
}

func checkConnectHeaders(d *spec.Descriptor) error {
	for name, path := range d.Runtime.API.ConnectMap.Headers {
		if !headerNamePattern().MatchString(name) || !pathPattern().MatchString(path) {
			return text.Invalid(d.ID, "runtime.api.connect_map.headers[%q]: invalid header name or path %q", name, path)
		}
	}
	return nil
}
