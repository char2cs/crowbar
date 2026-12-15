package net

import (
	"math"
	"strings"
	"time"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"go.bytecodealliance.org/cm"
)

const (
	methodGet         = "GET"
	contentTypeHeader = "content-type"
)

type Fetcher struct {
	imports Imports
}

func New(imports Imports) Fetcher {
	return Fetcher{imports: imports}
}

func (f Fetcher) Fetch(req forge.FetchRequest) (
	resp forge.FetchResponse,
	err error,
) {
	response, failure := f.imports.Fetch(requestOf(req))
	if failure != nil {
		return forge.FetchResponse{}, guest.ErrorOf(*failure)
	}
	return responseOf(response), nil
}

func requestOf(req forge.FetchRequest) witnet.Request {
	timeout := cm.None[uint32]()
	if req.Timeout > 0 {
		timeout = cm.Some(uint32(min(req.Timeout/time.Millisecond, math.MaxUint32)))
	}
	return witnet.Request{
		Method:    methodGet,
		URL:       req.URL,
		Headers:   cm.ToList([][2]string{}),
		Body:      cm.None[cm.List[uint8]](),
		TimeoutMs: timeout,
	}
}

func responseOf(response witnet.Response) forge.FetchResponse {
	return forge.FetchResponse{
		Status:      int(response.Status),
		ContentType: headerValue(response.Headers.Slice(), contentTypeHeader),
		Body:        response.Body.Slice(),
	}
}

func headerValue(
	headers [][2]string,
	name string,
) string {
	for _, header := range headers {
		if strings.EqualFold(header[0], name) {
			return header[1]
		}
	}
	return ""
}
