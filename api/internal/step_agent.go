package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/core/config"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/domain"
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
	if _, err = in.agent.Providers().List(context.WithoutCancel(ctx)); err != nil {
		slog.WarnContext(ctx, "agent: model discovery warmup", "err", err)
	}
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
	ports = agentCore(e, in)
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
) agent.Ports {
	texts := config.NewTexts(config.GetPrompts())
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
	}
}

func agentFolders(
	in layers,
	ports *agent.Ports,
) {
	repo := in.repos.Folder
	placement := folder.NewAgentPlacement(repo)
	ports.Placement = placement
	ports.PlacementOwner = placement
	ports.PlacementTree = folder.NewThreadTree(repo)
	ports.PlacementFolders = folder.NewPlacementFolders(in.repos.SpaceReader)
	ports.ThreadFolders = folder.NewThreadFolders(repo)
	ports.OwnedFolders = folder.NewOwnedFolders(repo)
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
	if ports.ProviderPreferences, err = openRows[domain.AgentProviderPreference](db); err != nil {
		return err
	}
	if ports.ManifestFetch, err = openRows[domain.AgentModelManifestFetch](db); err != nil {
		return err
	}
	if ports.PermissionDefaults, err = openRows[domain.AgentPermissionDefault](db); err != nil {
		return err
	}
	ports.ChatTelemetry, err = openRows[domain.AgentChatTelemetry](db)
	return err
}
