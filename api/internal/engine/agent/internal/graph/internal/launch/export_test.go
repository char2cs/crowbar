package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

func NewAPITurnHook(
	hook deadletter.IngestHook,
) func(ctx context.Context, runnerID, providerID, event string, raw []byte) (reply []byte, held answer.Waiter, err error) {
	return apiTurnHooks{hook: hook}.Hook
}

func NewAttachmentText(
	paths env.Paths,
) func(home, threadID, text string) string {
	return attachmentText{paths: paths}.Materialize
}

func NewSpawnTokens(
	injector mcpinject.Injector,
) render.Tokens {
	return spawnTokens{injector: injector}
}

func NewSelectionPlan(
	resolver permission.SelectionResolver,
) step.SelectionPlan {
	return selectionPlan{resolver: resolver}
}

func NewThreadContexts(
	briefing handoff.Handoff,
) supplier.ThreadContexts {
	return threadContexts{handoff: briefing}
}
