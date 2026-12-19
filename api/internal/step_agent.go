package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"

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
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	ports, err := agentPorts(e, in)
	if err != nil {
		return layers{}, nil, err
	}
	in.agent, err = agent.New(ctx, ports)
	if err != nil {
		return layers{}, nil, err
	}
	in.agent.LogDescriptorFindings(ctx)
	in.agent.WarmCatalog(ctx)
	running := in.agent
	return in, running.Shutdown, nil
}

func agentPorts(
	e env,
	in layers,
) (
	ports agent.Ports,
	err error,
) {
	db, err := in.adapters.Store(adapter.Agents).DB()
	if err != nil {
		return ports, fmt.Errorf("agents database: %w", err)
	}
	ports, err = agentCore(e, in)
	if err != nil {
		return ports, err
	}
	ports.DB = db
	events, ok := in.adapters.EventStore(adapter.Agents)
	if !ok {
		return ports, errNoAgentEvents
	}
	snapshots, ok := in.adapters.SnapshotStore(adapter.Agents)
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
	e env,
	in layers,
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
		Home:             e.home.Root(),
		Emitter:          in.bus,
		ThreadOffset:     in.bus,
		FooterDeclarer:   in.registry,
		Operations:       in.repos.AgentOps,
		ParkedOperations: in.repos.AgentOps,
		Terminal:         in.bench.Terminal,
		TerminalScreen:   in.bench.Terminal,
		Paths:            paths.NewThreadDirs(),
		BinPath:          binpath.NewResolver(),
		HookURL:          hookurl.NewReader(),
		Servers:          in.toolset,
		Blobs:            in.adapters.Blobs(),
		BlobNaming:       in.adapters.Blobs(),
		PromptTexts:      texts,
		HandoffTexts:     texts,
		HTTP:             &http.Client{},
		DaemonHost:       e.address,
		CrowbarBin:       e.crowbarBin,
		AnswerAfter:      e.clock.After,
		Now:              e.clock.Now,
	}, nil
}

func agentFolders(
	in layers,
	ports *agent.Ports,
) {
	repo := in.repos.Folder
	placement := folderagent.NewPlacement(repo)
	ports.Placement = placement
	ports.PlacementOwner = placement
	ports.PlacementTree = folderagent.NewTree(repo)
	ports.PlacementFolders = folderagent.NewRoots(in.repos.SpaceReader)
	ports.ThreadFolders = folderagent.NewFolders(repo)
	ports.OwnedFolders = folderagent.NewOwned(repo)
}

func agentLedger(
	in layers,
	ports *agent.Ports,
) {
	ledger := in.adapters.Ledger()
	ports.Ledger = ledger
	ports.LedgerReader = ledger
	ports.LedgerSweep = ledger
	ports.LedgerOwners = ledger
	ports.LedgerWindow = ledger
	ports.LedgerDeadLetters = ledger
	ports.LedgerFeed = ledger
}

func agentStores(
	in layers,
	ports *agent.Ports,
) (
	err error,
) {
	db := in.adapters.Store(adapter.Agents)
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
