//go:build tinygo

package importset

import (
	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/net"
)

func netImports() net.Imports {
	return net.Imports{Fetch: fetch}
}

func fetch(req witnet.Request) (
	response witnet.Response,
	failure *witnet.Error,
) {
	result := witnet.Fetch(req)
	if failure = result.Err(); failure != nil {
		return witnet.Response{}, failure
	}
	return *result.OK(), nil
}
