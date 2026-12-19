package apiserve

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const contextInjectionPoint = "context"

type Transport interface {
	ForSurface(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx model.TemplateCtx,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	)
	AttachArgv(
		d *spawn.AliasDescriptor,
		tctx model.TemplateCtx,
	) []string
}

type transport struct {
	start   Start
	session Session
	pump    Pump
	plan    surface.SpawnSelectionPlan
	divider workdir.RunnerDivider
}

func NewTransport(
	start Start,
	session Session,
	pump Pump,
	plan surface.SpawnSelectionPlan,
	divider workdir.RunnerDivider,
) Transport {
	return &transport{start: start, session: session, pump: pump, plan: plan, divider: divider}
}

func (t *transport) ForSurface(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx model.TemplateCtx,
	resumeContext string,
	storedSurface string,
) (
	attachArgv []string,
	err error,
) {
	if !surface.APIDrivesSurface(d, surface.ForSpawn(d, storedSurface)) {
		return nil, nil
	}
	attachArgv, err = t.apply(ctx, runnerID, d, tctx, resumeContext)
	if err == nil || errors.Is(err, protocol.ErrApidriverSessionLost) {
		return attachArgv, err
	}
	if surface.APIIsOnlyChannel(d, storedSurface) {
		return nil, &apiproc.ApiserveFailure{Cause: err}
	}
	t.divider.Divide(ctx, tctx.ChatID, ledger.MarkerWarning, fmt.Sprintf(
		"Crowbar could not connect to %s (%v). Stop the chat and send again to retry.", d.DisplayName, err,
	))
	return nil, nil
}

func (t *transport) apply(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx model.TemplateCtx,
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

func (t *transport) injectResumeContext(
	ctx context.Context,
	conn *live.RunnerConn,
	runnerID string,
	tctx model.TemplateCtx,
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

func (t *transport) attachArgv(
	d *spawn.AliasDescriptor,
	tctx model.TemplateCtx,
) []string {
	if !d.Runtime.Hotswap {
		return nil
	}
	return t.AttachArgv(d, tctx)
}

func (t *transport) AttachArgv(
	d *spawn.AliasDescriptor,
	tctx model.TemplateCtx,
) []string {
	selection := model.Selection{Model: tctx.Model, Effort: tctx.Effort, PermissionLevel: tctx.PermissionLevel}
	argv, declared := spawn.APIAttachArgv(d, tctx, t.plan.Steps(d, selection))
	if !declared {
		return nil
	}
	return argv
}
