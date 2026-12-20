package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter"
	folderagent "github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/core/config"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var (
	errNoAgentEvents    = errors.New("agents event store is not opened")
	errNoAgentSnapshots = errors.New("agents snapshot store is not opened")
)

func openAgent(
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
	in.Agent, err = agent.New(ctx, ports)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Agent.LogDescriptorFindings(ctx)
	in.Agent.WarmCatalog(ctx)
	running := in.Agent
	return in, running.Shutdown, nil
}

func agentPorts(
	e stack.Env,
	in stack.Layers,
) (
	ports agent.Ports,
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

func agentCore(
	e stack.Env,
	in stack.Layers,
) (
	agent.Ports,
	error,
) {
	prompts, err := config.LoadPrompts()
	if err != nil {
		return agent.Ports{}, fmt.Errorf("agent prompts: %w", err)
	}
	texts := config.NewTexts(prompts)
	return agent.Ports{
		Home:             e.Home.Root(),
		Emitter:          in.Bus,
		ThreadOffset:     in.Bus,
		FooterDeclarer:   in.Registry,
		Operations:       in.Repos.AgentOps,
		ParkedOperations: in.Repos.AgentOps,
		Terminal:         in.Bench.Terminal,
		TerminalScreen:   in.Bench.Terminal,
		Paths:            paths.NewThreadDirs(),
		BinPath:          binpath.NewResolver(),
		HookURL:          hookurl.NewReader(),
		Servers:          in.Toolset,
		Blobs:            in.Adapters.Blobs(),
		BlobNaming:       in.Adapters.Blobs(),
		PromptTexts:      texts,
		HandoffTexts:     texts,
		HTTP:             &http.Client{},
		DaemonHost:       e.Address,
		CrowbarBin:       e.CrowbarBin,
		AnswerAfter:      e.Clock.After,
		Now:              e.Clock.Now,
	}, nil
}

func agentFolders(
	in stack.Layers,
	ports *agent.Ports,
) {
	repo := in.Repos.Folder
	placement := folderagent.NewPlacement(repo)
	ports.Placement = placement
	ports.PlacementOwner = placement
	ports.PlacementTree = folderagent.NewTree(repo)
	ports.PlacementFolders = folderagent.NewRoots(in.Repos.SpaceReader)
	ports.ThreadFolders = folderagent.NewFolders(repo)
	ports.OwnedFolders = folderagent.NewOwned(repo)
}

func agentLedger(
	in stack.Layers,
	ports *agent.Ports,
) {
	ledger := in.Adapters.Ledger()
	ports.Ledger = ledger
	ports.LedgerReader = ledger
	ports.LedgerSweep = ledger
	ports.LedgerOwners = ledger
	ports.LedgerWindow = ledger
	ports.LedgerDeadLetters = ledger
	ports.LedgerFeed = ledger
}

func agentStores(
	in stack.Layers,
	ports *agent.Ports,
) (
	err error,
) {
	db := in.Adapters.Store(adapter.Agents)
	if ports.ProviderPreferences, err = openRows[domainagent.ProviderPreference](db); err != nil {
		return err
	}
	if ports.ManifestFetch, err = openRows[domainagent.ModelManifestFetch](db); err != nil {
		return err
	}
	if ports.PermissionDefaults, err = openRows[permission.Default](db); err != nil {
		return err
	}
	ports.ChatTelemetry, err = openRows[domainagent.ChatTelemetry](db)
	return err
}
