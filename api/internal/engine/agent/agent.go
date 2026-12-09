package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Agent struct {
	records *thread.RecordStore
	threads *Threads
}

func New(
	ctx context.Context,
	ports Ports,
) (
	agent *Agent,
	err error,
) {
	records, err := thread.NewRecordStore(ctx, ports.DB, ports.Events, ports.Snapshots, ports.Emitter)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	permissions := permissionSettings{
		defaults:    provider.NewLevel(ports.PermissionDefaults),
		descriptors: descriptor.New(ports.Home),
		levels:      lifecycle.NewPermissionLevels(domain.PermissionLevels()),
	}
	aggregate := thread.New(thread.CreateDeps{
		Records:     records,
		Running:     thread.NewLiveRunning(),
		Placement:   ports.Placement,
		Ledger:      ports.Ledger,
		Footers:     ports.Footers,
		Roots:       ports.Roots,
		Permissions: permissions,
		Subtree:     ports.Subtrees,
		Now:         ports.Now,
	})
	return &Agent{records: records, threads: &Threads{thread: aggregate, records: records}}, nil
}

func (a *Agent) Threads() *Threads {
	return a.threads
}

func (a *Agent) Shutdown(
	ctx context.Context,
) error {
	return a.records.Shutdown(ctx)
}
