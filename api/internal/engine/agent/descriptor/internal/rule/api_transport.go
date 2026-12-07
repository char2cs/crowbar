package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkAPITransport(d *spec.Descriptor) error {
	api := d.Runtime.API
	if err := checkRemember(d); err != nil {
		return err
	}
	if declaresNoAPI(api) {
		return nil
	}
	switch api.Delivery {
	case spec.APIDeliveryWebsocket:
		return checkWebsocket(d)
	case spec.APIDeliveryHTTP:
		return checkHTTP(d)
	case spec.APIDeliveryStdio:
		return checkStdio(d)
	}
	if len(api.Serve) == 0 {
		return nil
	}
	return invalid(d.ID, "runtime.api.delivery must be stdio, websocket or http, got %q", api.Delivery)
}

func declaresNoAPI(api spec.APISpec) bool {
	if len(api.Serve) > 0 || api.Delivery != "" {
		return false
	}
	if api.Format != "" {
		return false
	}
	return len(api.Connect) == 0 && api.StaticURL == ""
}

func checkStdio(d *spec.Descriptor) error {
	api := d.Runtime.API
	if len(api.Serve) == 0 {
		return invalid(d.ID, "runtime.api.delivery stdio requires runtime.api.serve")
	}
	if api.Format != spec.APIFormatNDJSON {
		return invalid(d.ID, "runtime.api.format must be %q, got %q", spec.APIFormatNDJSON, api.Format)
	}
	return nil
}

func checkEndpoint(
	d *spec.Descriptor,
	format string,
) error {
	api := d.Runtime.API
	if len(api.Serve) > 0 {
		return invalid(d.ID, "runtime.api.serve is only for delivery stdio, not %q", api.Delivery)
	}
	if api.Format != format {
		return invalid(d.ID, "runtime.api.format must be %q, got %q", format, api.Format)
	}
	return checkConnect(d)
}

func checkWebsocket(d *spec.Descriptor) error {
	if err := checkEndpoint(d, spec.APIFormatJSONRPCText); err != nil {
		return err
	}
	if hasHTTPOnlyFields(d.Runtime.API) {
		return invalid(d.ID, "runtime.api auth, requests and stream are only for delivery http")
	}
	return nil
}

func hasHTTPOnlyFields(api spec.APISpec) bool {
	if api.Auth != (spec.AuthSpec{}) || len(api.Requests) > 0 {
		return true
	}
	return api.Stream.Path != ""
}

func checkConnect(d *spec.Descriptor) error {
	api := d.Runtime.API
	if len(api.Connect) == 0 && api.StaticURL == "" {
		return invalid(d.ID, "runtime.api needs connect or static_url to name an endpoint")
	}
	if len(api.Connect) > 0 && api.StaticURL != "" {
		return invalid(d.ID, "runtime.api.connect and static_url are exclusive")
	}
	if len(api.Connect) > 0 && connectArgvBroken(api) {
		return invalid(d.ID, "runtime.api.connect needs non-empty argv and connect_map.url")
	}
	if len(api.Connect) == 0 && connectMapSet(api) {
		return invalid(d.ID, "runtime.api.connect_map has no connect output to read")
	}
	return checkConnectHeaders(d)
}

func connectArgvBroken(api spec.APISpec) bool {
	return hasEmptyArg(api.Connect) || api.ConnectMap.URL == ""
}

func connectMapSet(api spec.APISpec) bool {
	if api.ConnectMap.URL != "" || api.ConnectMap.Protocols != "" {
		return true
	}
	return api.ConnectMap.Credential != "" || len(api.ConnectMap.Headers) > 0
}

func checkConnectHeaders(d *spec.Descriptor) error {
	for name, path := range d.Runtime.API.ConnectMap.Headers {
		if !headerNamePattern().MatchString(name) || !pathPattern().MatchString(path) {
			return invalid(d.ID, "runtime.api.connect_map.headers[%q]: invalid header name or path %q", name, path)
		}
	}
	return nil
}
