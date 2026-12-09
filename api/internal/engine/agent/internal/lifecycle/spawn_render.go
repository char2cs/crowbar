package lifecycle

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/config"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const sectionSeparator = "\n\n"

type SpawnRender struct {
	cfg    SpawnConfig
	tokens SpawnTokens
}

func NewSpawnRender(
	cfg SpawnConfig,
	tokens SpawnTokens,
) *SpawnRender {
	return &SpawnRender{cfg: cfg, tokens: tokens}
}

func (r *SpawnRender) Render(
	in SpawnContext,
) (
	tctx model.TemplateCtx,
	inject bool,
) {
	threadID := in.Record.ID
	tctx = model.TemplateCtx{
		Tmp:             in.TmpDir,
		Cwd:             canonicalDir(in.WorkDir),
		CrowbarBin:      r.cfg.CrowbarBin,
		CrowbarHome:     r.cfg.Home,
		AttachmentsDir:  paths.AttachmentsDir(r.cfg.Home, threadID),
		DaemonHost:      r.cfg.DaemonHost,
		Segid:           in.RunnerID,
		RunnerToken:     r.tokens.MintRunner(in.RunnerID),
		RelayID:         in.RelayID,
		RelayDir:        paths.RelayDir(r.cfg.Home, threadID),
		RelayToken:      r.relayToken(in.RelayID),
		HookBase:        hookBase(r.cfg.Home),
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
	prompts := config.GetPrompts()
	tctx.ContextPointer = spawn.Expand(prompts.HandoffPointer, tctx)
	tctx.Context = composeContext(spawn.Expand(prompts.CapabilitiesInstruction, tctx), in.Threads, in.Conversation)
	return tctx, in.Conversation != "" || !in.Resuming
}

func (r *SpawnRender) relayToken(
	relayID string,
) string {
	if relayID == "" {
		return ""
	}
	return r.tokens.MintRelay(relayID)
}

func hookBase(
	home string,
) string {
	base, err := hookurl.Read(home)
	if err != nil {
		slog.Error("lifecycle: the hook listener is not published; this CLI's hooks will not reach the daemon",
			"home", home, "err", err)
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
