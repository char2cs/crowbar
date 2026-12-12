package internal

import (
	"context"
	"fmt"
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

func (b *builder) openAgent(
	ctx context.Context,
) (
	err error,
) {
	ports, err := b.agentPorts()
	if err != nil {
		return err
	}
	b.agent, err = agent.New(ctx, ports)
	return err
}

func (b *builder) agentPorts() (
	ports agent.Ports,
	err error,
) {
	db, err := b.adapters.Store(adapter.Agents).DB()
	if err != nil {
		return ports, fmt.Errorf("agents database: %w", err)
	}
	ports = b.agentCore()
	ports.DB = db
	ports.Events, _ = b.adapters.EventStore(adapter.Agents)
	ports.Snapshots, _ = b.adapters.SnapshotStore(adapter.Agents)
	if err = b.agentStores(&ports); err != nil {
		return ports, err
	}
	b.agentFolders(&ports)
	b.agentLedger(&ports)
	return ports, nil
}

func (b *builder) agentCore() agent.Ports {
	texts := config.NewTexts(config.GetPrompts())
	return agent.Ports{
		Home:           b.home.Root(),
		Emitter:        b.bus,
		ThreadOffset:   b.bus,
		FooterDeclarer: b.registry,
		Operations:     b.repos.AgentOps,
		Terminal:       b.bench.Terminal,
		TerminalScreen: b.bench.Terminal,
		Paths:          paths.NewThreadDirs(),
		BinPath:        binpath.NewResolver(),
		HookURL:        hookurl.NewReader(),
		Servers:        b.toolset,
		Blobs:          b.adapters.Blobs(),
		BlobNaming:     b.adapters.Blobs(),
		PromptTexts:    texts,
		HandoffTexts:   texts,
		HTTP:           &http.Client{},
		DaemonHost:     b.address,
		CrowbarBin:     b.crowbarBin,
		AnswerAfter:    b.clock.After,
		Now:            b.clock.Now,
	}
}

func (b *builder) agentFolders(
	ports *agent.Ports,
) {
	repo := b.repos.Folder
	placement := folder.NewAgentPlacement(repo)
	ports.Placement = placement
	ports.PlacementOwner = placement
	ports.PlacementTree = folder.NewThreadTree(repo)
	ports.PlacementFolders = folder.NewPlacementFolders(b.repos.SpaceReader)
	ports.ThreadFolders = folder.NewThreadFolders(repo)
	ports.OwnedFolders = folder.NewOwnedFolders(repo)
}

func (b *builder) agentLedger(
	ports *agent.Ports,
) {
	ledger := b.adapters.Ledger()
	ports.Ledger = ledger
	ports.LedgerReader = ledger
	ports.LedgerSweep = ledger
	ports.LedgerOwners = ledger
	ports.LedgerWindow = ledger
	ports.LedgerDeadLetters = ledger
	ports.LedgerFeed = ledger
}

func (b *builder) agentStores(
	ports *agent.Ports,
) (
	err error,
) {
	db := b.adapters.Store(adapter.Agents)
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
