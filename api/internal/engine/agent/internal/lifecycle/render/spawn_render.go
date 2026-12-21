package render

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const sectionSeparator = "\n\n"

type SpawnRender interface {
	Render(
		in spawnsite.SpawnContext,
	) (
		tctx template.Values,
		inject bool,
	)
}

type spawnRender struct {
	cfg     spawnsite.SpawnConfig
	tokens  SpawnTokens
	paths   port.Paths
	hookURL port.HookURL
	prompts port.PromptTexts
}

func NewSpawnRender(
	cfg spawnsite.SpawnConfig,
	tokens SpawnTokens,
	paths port.Paths,
	hookURL port.HookURL,
	prompts port.PromptTexts,
) SpawnRender {
	return &spawnRender{cfg: cfg, tokens: tokens, paths: paths, hookURL: hookURL, prompts: prompts}
}

func (r *spawnRender) Render(
	in spawnsite.SpawnContext,
) (
	tctx template.Values,
	inject bool,
) {
	threadID := in.Record.ID
	tctx = template.Values{
		Tmp:             in.TmpDir,
		Cwd:             canonicalDir(in.WorkDir),
		CrowbarBin:      r.cfg.CrowbarBin,
		CrowbarHome:     r.cfg.Home,
		AttachmentsDir:  r.paths.AttachmentsDir(r.cfg.Home, threadID),
		DaemonHost:      r.cfg.DaemonHost,
		Segid:           in.RunnerID,
		RunnerToken:     r.tokens.MintRunner(in.RunnerID),
		RelayID:         in.RelayID,
		RelayDir:        r.paths.RelayDir(r.cfg.Home, threadID),
		RelayToken:      r.relayToken(in.RelayID),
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
	tctx.Context = composeContext(spawn.Expand(r.prompts.CapabilitiesInstruction(), tctx), in.Threads, in.Conversation)
	return tctx, in.Conversation != "" || !in.Resuming
}

func (r *spawnRender) relayToken(
	relayID string,
) string {
	if relayID == "" {
		return ""
	}
	return r.tokens.MintRelay(relayID)
}

func (r *spawnRender) hookBase() string {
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
