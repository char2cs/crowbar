package system

import (
	"errors"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	fakepair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"go.bytecodealliance.org/cm"
)

func tnetEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindUnavailable {
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(err.Error())
}

func tnetFakeRequestOf(req witnet.Request) (mapped net.NetRequest) {
	mapped = net.NetRequest{Method: req.Method, URL: req.URL, TimeoutMs: req.TimeoutMs.Some()}
	for _, header := range req.Headers.Slice() {
		mapped.Headers = append(mapped.Headers, fakepair.Pair{Key: header[0], Value: header[1]})
	}
	return mapped
}

func tnetWireResponseOf(response net.NetResponse) witnet.Response {
	var headers [][2]string
	for _, header := range response.Headers {
		headers = append(headers, [2]string{header.Key, header.Value})
	}
	return witnet.Response{Status: response.Status, Headers: cm.ToList(headers), Body: cm.ToList(response.Body)}
}

func NetTable(source *net.Net) hostnet.Imports {
	return hostnet.Imports{
		Fetch: func(req witnet.Request) (
			response witnet.Response,
			failure *witnet.Error,
		) {
			fetched, err := source.Fetch(tnetFakeRequestOf(req))
			if err != nil {
				fault := tnetEncodeFault(err)
				return witnet.Response{}, &fault
			}
			return tnetWireResponseOf(fetched), nil
		},
	}
}
