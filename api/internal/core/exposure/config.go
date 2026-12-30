package exposure

import (
	"context"
	"net"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/core/tlsid"
)

type Config struct {
	Root       string
	NewServer  func() *http.Server
	Listen     func(addr string, id *tlsid.Identity) (net.Listener, error)
	Interfaces func() ([]net.Addr, error)
	LocalName  func(context.Context) string
}
