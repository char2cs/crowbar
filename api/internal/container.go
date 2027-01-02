package internal

import (
	"net"
	"net/http"
	"sync"

	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratesession "github.com/char2cs/crowbar/api/internal/core/migrate/session"

	"github.com/char2cs/crowbar/api/internal/internal/silent"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

type Container struct {
	home      home.Home
	version   string
	listeners []net.Listener
	exposure  *exposure.Exposure
	server    *http.Server
	silent    *silent.Conns
	gate      *bootgate.Gate
	serveErr  chan error
	serving   sync.WaitGroup
	session   *migratesession.Session
	stack     *stack.Stack
	hooks     *hooklistener.Listener
	hub       stream.Hub
	api       *crowbarapi.Container
}
