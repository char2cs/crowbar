package agent

import (
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/core/config"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func agentCore(
	e stack.Env,
	in stack.Layers,
) (
	engineagent.Ports,
	error,
) {
	prompts, err := config.LoadPrompts()
	if err != nil {
		return engineagent.Ports{}, fmt.Errorf("agent prompts: %w", err)
	}
	texts := config.NewTexts(prompts)
	return engineagent.Ports{
		Home:             e.Home.Root(),
		Emitter:          in.Bus,
		ThreadOffset:     in.Bus,
		FooterDeclarer:   in.Registry.Footing,
		Operations:       in.Repos.Operation.Agent,
		ParkedOperations: in.Repos.Operation.Agent,
		Terminal:         in.Bench.Terminal,
		TerminalScreen:   in.Bench.Terminal,
		Paths:            paths.NewThreadDirs(),
		BinPath:          binpath.NewResolver(),
		HookURL:          hookurl.NewReader(),
		Servers:          in.Toolset,
		Blobs:            in.Adapters.Blobs(),
		BlobNaming:       in.Adapters.Blobs(),
		BlobCollector:    in.Adapters.Blobs(),
		LedgerRefs:       in.Adapters.Ledger(),
		PromptTexts:      texts,
		HandoffTexts:     texts,
		HTTP:             &http.Client{},
		DaemonHost:       e.Address,
		CrowbarBin:       e.CrowbarBin,
		AnswerAfter:      e.Clock.After,
		Now:              e.Clock.Now,
	}, nil
}
