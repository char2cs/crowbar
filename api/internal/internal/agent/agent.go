package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter"
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

var (
	errNoAgentEvents    = errors.New("agents event store is not opened")
	errNoAgentSnapshots = errors.New("agents snapshot store is not opened")
)

func Open(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	ports, err := agentPorts(e, in)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Agent, err = engineagent.New(ctx, ports)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Agent.Lifecycle.LogDescriptorFindings(ctx)
	in.Agent.Lifecycle.WarmCatalog(ctx)
	running := in.Agent
	return in, running.Lifecycle.Shutdown, nil
}

func agentPorts(
	e stack.Env,
	in stack.Layers,
) (
	ports engineagent.Ports,
	err error,
) {
	db, err := in.Adapters.Store(adapter.Agents).DB()
	if err != nil {
		return ports, fmt.Errorf("agents database: %w", err)
	}
	ports, err = agentCore(e, in)
	if err != nil {
		return ports, err
	}
	ports.DB = db
	events, ok := in.Adapters.EventStore(adapter.Agents)
	if !ok {
		return ports, errNoAgentEvents
	}
	snapshots, ok := in.Adapters.SnapshotStore(adapter.Agents)
	if !ok {
		return ports, errNoAgentSnapshots
	}
	ports.Events, ports.Snapshots = events, snapshots
	if err = agentStores(in, &ports); err != nil {
		return ports, err
	}
	agentFolders(in, &ports)
	agentLedger(in, &ports)
	return ports, nil
}
