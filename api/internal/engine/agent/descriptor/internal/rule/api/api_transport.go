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

func declaresNoAPI(api api.Spec) bool {
	if len(api.Serve) > 0 || api.Delivery != "" {
		return false
	}
	if api.Format != "" {
		return false
	}
	return len(api.Connect) == 0 && api.StaticURL == ""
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
	api := d.Runtime.API
	if len(api.Serve) > 0 {
		return text.Invalid(d.ID, "runtime.api.serve is only for delivery stdio, not %q", api.Delivery)
	}
	if api.Format != format {
		return text.Invalid(d.ID, "runtime.api.format must be %q, got %q", format, api.Format)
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
	api := d.Runtime.API
	if len(api.Connect) == 0 && api.StaticURL == "" {
		return text.Invalid(d.ID, "runtime.api needs connect or static_url to name an endpoint")
	}
	if len(api.Connect) > 0 && api.StaticURL != "" {
		return text.Invalid(d.ID, "runtime.api.connect and static_url are exclusive")
	}
	if len(api.Connect) > 0 && connectArgvBroken(api) {
		return text.Invalid(d.ID, "runtime.api.connect needs non-empty argv and connect_map.url")
	}
	if len(api.Connect) == 0 && connectMapSet(api) {
		return text.Invalid(d.ID, "runtime.api.connect_map has no connect output to read")
	}
	return checkConnectHeaders(d)
}

func connectArgvBroken(api api.Spec) bool {
	return text.HasEmptyArg(api.Connect) || api.ConnectMap.URL == ""
}

func connectMapSet(api api.Spec) bool {
	if api.ConnectMap.URL != "" || api.ConnectMap.Protocols != "" {
		return true
	}
	return api.ConnectMap.Credential != "" || len(api.ConnectMap.Headers) > 0
}

func checkConnectHeaders(d *spec.Descriptor) error {
	for name, path := range d.Runtime.API.ConnectMap.Headers {
		if !headerNamePattern().MatchString(name) || !pathPattern().MatchString(path) {
			return text.Invalid(d.ID, "runtime.api.connect_map.headers[%q]: invalid header name or path %q", name, path)
		}
	}
	return nil
}
