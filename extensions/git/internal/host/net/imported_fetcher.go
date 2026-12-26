package net

import (
	"math"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

const (
	methodGet         = "GET"
	contentTypeHeader = "content-type"
)

type importedFetcher struct {
	imports Imports
}

func New(imports Imports) Fetcher {
	return importedFetcher{imports: imports}
}

func (f importedFetcher) Fetch(req avatar.FetchRequest) (
	resp avatar.FetchResponse,
	err error,
) {
	response, failure := f.imports.Fetch(requestOf(req))
	if failure != nil {
		return avatar.FetchResponse{}, host.Error(f.imports.Release, *failure)
	}
	return responseOf(f.imports.Release, response), nil
}

func requestOf(req avatar.FetchRequest) witnet.Request {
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

func responseOf(
	release handover.Release,
	response witnet.Response,
) avatar.FetchResponse {
	return avatar.FetchResponse{
		Status:      int(response.Status),
		ContentType: headerValue(handover.Records(release, response.Headers, handover.Pair), contentTypeHeader),
		Body:        handover.Values(release, response.Body),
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
