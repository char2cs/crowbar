package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const contextInjectionPoint = "context"

type ApiserveTransport struct {
	start   *ApiserveStart
	session *ApiserveSession
	pump    *ApiservePump
	plan    SpawnSelectionPlan
	divider *RunnerDivider
}

func NewApiserveTransport(
	start *ApiserveStart,
	session *ApiserveSession,
	pump *ApiservePump,
	plan SpawnSelectionPlan,
	divider *RunnerDivider,
) *ApiserveTransport {
	return &ApiserveTransport{start: start, session: session, pump: pump, plan: plan, divider: divider}
}

func (t *ApiserveTransport) ForSurface(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Ctx,
	resumeContext string,
	storedSurface string,
) (
	attachArgv []string,
	err error,
) {
	if !APIDrivesSurface(d, SurfaceForSpawn(d, storedSurface)) {
		return nil, nil
	}
	attachArgv, err = t.apply(ctx, runnerID, d, tctx, resumeContext)
	if err == nil || errors.Is(err, protocol.ErrApidriverSessionLost) {
		return attachArgv, err
	}
	if APIIsOnlyChannel(d, storedSurface) {
		return nil, &ApiserveFailure{cause: err}
	}
	t.divider.Divide(ctx, tctx.ChatID, transcript.LedgerMarkerWarning, fmt.Sprintf(
		"Crowbar could not connect to %s (%v). Stop the chat and send again to retry.", d.DisplayName, err))
	return nil, nil
}

func (t *ApiserveTransport) apply(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Ctx,
	resumeContext string,
) (
	attachArgv []string,
	err error,
) {
	conn, connCtx, err := t.start.Start(ctx, runnerID, d, tctx)
	if err != nil || conn == nil {
		return nil, err
	}
	tctx.Session, err = t.session.Establish(ctx, conn, runnerID, d.ID, tctx)
	if err != nil {
		return nil, err
	}
	t.injectResumeContext(ctx, conn, runnerID, tctx, resumeContext)
	conn.Bind(d, tctx)
	t.pump.Run(connCtx, runnerID, d.ID, conn)
	return t.attachArgv(d, tctx), nil
}

func (t *ApiserveTransport) injectResumeContext(
	ctx context.Context,
	conn *RunnerConn,
	runnerID string,
	tctx template.Ctx,
	resumeContext string,
) {
	if resumeContext == "" {
		return
	}
	err := conn.Driver.InjectAt(ctx, contextInjectionPoint, map[string]string{
		"session_id": tctx.Session,
		"context":    resumeContext,
	})
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: inject resume context", "err", err, "runner_id", runnerID)
	}
}

func (t *ApiserveTransport) attachArgv(
	d *spawn.AliasDescriptor,
	tctx template.Ctx,
) []string {
	if !d.Runtime.Hotswap {
		return nil
	}
	return t.AttachArgv(d, tctx)
}

func (t *ApiserveTransport) AttachArgv(
	d *spawn.AliasDescriptor,
	tctx template.Ctx,
) []string {
	selection := modelselection.Selection{Model: tctx.Model, Effort: tctx.Effort, PermissionLevel: tctx.PermissionLevel}
	argv, declared := spawn.APIAttachArgv(d, tctx, t.plan.Steps(d, selection))
	if !declared {
		return nil
	}
	return argv
}
