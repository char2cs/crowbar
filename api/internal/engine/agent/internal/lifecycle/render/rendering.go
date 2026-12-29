package render

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
)

const sectionSeparator = "\n\n"

type rendering struct {
	cfg     environment.Config
	tokens  Tokens
	paths   env.Paths
	hookURL hook.URL
	prompts prompt.Texts
}

func NewRender(
	cfg environment.Config,
	tokens Tokens,
	paths env.Paths,
	hookURL hook.URL,
	prompts prompt.Texts,
) Render {
	return &rendering{cfg: cfg, tokens: tokens, paths: paths, hookURL: hookURL, prompts: prompts}
}

func (r *rendering) Render(
	in environment.Context,
) (
	tctx template.Values,
	inject bool,
) {
	threadID := in.Record.ID
	tctx = template.Values{
		Tmp:             in.TmpDir,
		Cwd:             site.CanonicalDir(in.WorkDir),
		CrowbarBin:      r.cfg.CrowbarBin,
		CrowbarHome:     r.cfg.Home,
		AttachmentsDir:  r.paths.AttachmentsDir(r.cfg.Home, threadID),
		DaemonHost:      r.cfg.DaemonHost,
		Segid:           in.RunnerID,
		RunnerToken:     r.tokens.MintRunner(in.RunnerID),
		RelayID:         in.RelayID,
		RelayDir:        r.paths.RelayDir(r.cfg.Home, threadID),
		RelayToken:      r.relayToken(in.RelayID, in.RunnerID),
		HookBase:        r.hookBase(),
		Provider:        in.ProviderID,
		ProjectID:       in.Record.SpaceID,
		ChatID:          threadID,
		GapTurns:        strconv.Itoa(in.GapTurns),
		Message:         in.PromptMessage,
		Model:           in.Selection.Model,
		Effort:          in.Selection.Effort,
		PermissionVars:  in.PermissionVars,
		ModelParts:      in.ModelParts,
		PermissionLevel: in.Selection.PermissionLevel,
		Session:         in.LaunchSessionID,
	}
	tctx.ContextPointer = spawn.Expand(r.prompts.HandoffPointer(), tctx)
	tctx.Context = composeContext(r.toolsContext(in, tctx), in.Conversation)
	return tctx, tctx.Context != "" && (in.Conversation != "" || !in.Resuming)
}

func (r *rendering) toolsContext(
	in environment.Context,
	tctx template.Values,
) string {
	if !in.Tools {
		return ""
	}
	return composeContext(spawn.Expand(r.prompts.CapabilitiesInstruction(), tctx), in.Threads)
}

func (r *rendering) relayToken(
	relayID string,
	runnerID string,
) string {
	if relayID == "" {
		return ""
	}
	return r.tokens.MintRelay(relayID, runnerID)
}

func (r *rendering) hookBase() string {
	base, err := r.hookURL.Read(r.cfg.Home)
	if err != nil {
		slog.Error("lifecycle: the hook listener is not published; this CLI's hooks will not reach the daemon",
			"home", r.cfg.Home, "err", err)
		return ""
	}
	return base
}

func composeContext(
	sections ...string,
) string {
	parts := make([]string, 0, len(sections))
	for _, section := range sections {
		if section != "" {
			parts = append(parts, section)
		}
	}
	return strings.Join(parts, sectionSeparator)
}
