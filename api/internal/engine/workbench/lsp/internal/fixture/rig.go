package fixture

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/token"
)

const (
	Cwd            = "/threads/one"
	OtherCwd       = "/threads/two"
	Tree           = "/tree"
	GoFile         = "/tree/main.go"
	RelGoFile      = "pkg/util.go"
	UnknownFile    = "/tree/notes.unknownext"
	TestTimeout    = 5 * time.Second
	WedgedTimeout  = time.Millisecond
	NullResult     = `null`
	LocationOneRaw = `[{"uri":"file:///tree/pkg/target.go","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}}]`
)

type Rig struct {
	Server   *Server
	Requests *request.Forwarder[*Server]
	Docs     *document.Sync[*Server]
	Diag     *diagnostic.Store
	Tokens   *token.Tokens[*Server]
	Commands *command.Command[*Server]
	mu       sync.Mutex
	spawns   int
}

func (r *Rig) SpawnCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.spawns
}

func NewRig(
	server *Server,
) *Rig {
	return NewTimedRig(server, TestTimeout)
}

func NewTimedRig(
	server *Server,
	timeout time.Duration,
) (rg *Rig) {
	rg = &Rig{Server: server}
	reg := registry.New(nil)
	mgr := manager.New(reg, rg.spawn, FoundOnPath)
	rg.Requests = request.New(reg, mgr, timeout)
	rg.Docs = document.New(rg.Requests)
	rg.Diag = diagnostic.New()
	rg.Tokens = token.New(rg.Requests)
	rg.Commands = command.New(rg.Requests)
	mgr.OnDiagnostics(rg.Diag.Record)
	mgr.OnReleaseEmpty(func(emptied string) {
		rg.Diag.Evict(emptied)
		rg.Docs.Evict(emptied)
	})
	return rg
}

func FoundOnPath(
	command string,
) (
	path string,
	err error,
) {
	return "/usr/bin/" + command, nil
}

func (r *Rig) spawn(
	_ context.Context,
	_ registry.ServerSpec,
	_ string,
) (
	srv *Server,
	err error,
) {
	r.mu.Lock()
	r.spawns++
	r.mu.Unlock()
	if r.Server.SpawnErr != nil {
		return nil, r.Server.SpawnErr
	}
	return r.Server, nil
}
