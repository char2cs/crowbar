package apiserve

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const contextInjectionPoint = "context"

type transporting struct {
	start   startup.Start
	session startup.Session
	pump    relay.Pump
	plan    step.SelectionPlan
	divide  func(ctx context.Context, threadID, kind, detail string)
}

func NewTransport(
	start startup.Start,
	session startup.Session,
	pump relay.Pump,
	plan step.SelectionPlan,
	divide func(ctx context.Context, threadID, kind, detail string),
) Transport {
	return &transporting{start: start, session: session, pump: pump, plan: plan, divide: divide}
}

func (t *transporting) ForSurface(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Values,
	resumeContext string,
	storedSurface string,
) (
	attachArgv []string,
	err error,
) {
	if !step.APIDrivesSurface(d, step.ForSpawn(d, storedSurface)) {
		return nil, nil
	}
	attachArgv, err = t.apply(ctx, runnerID, d, tctx, resumeContext)
	if err == nil || errors.Is(err, protocol.ErrApidriverSessionLost) {
		return attachArgv, err
	}
	var neverStarted *flow.NotStarted
	if errors.As(err, &neverStarted) {
		return nil, err
	}
	if step.APIIsOnlyChannel(d, storedSurface) {
		return nil, &flow.ApiserveFailure{Cause: err}
	}
	slog.WarnContext(ctx, "lifecycle: api transport: not connected", "err", err, "runner_id", runnerID)
	t.divide(ctx, tctx.ChatID, modelsession.MarkerWarning, notConnected(d.DisplayName, err))
	return nil, nil
}

func notConnected(
	provider string,
	err error,
) string {
	said := "Crowbar could not connect to " + provider
	if reason, ok := protocol.APIFailureReason(err); ok {
		said += " (" + reason + ")"
	}
	return said + ". Stop the chat and send again to retry."
}

func (t *transporting) apply(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Values,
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
	conn.Agent, conn.Template = d, tctx
	t.pump.Run(connCtx, runnerID, d.ID, conn)
	return t.attachArgv(d, tctx), nil
}

func (t *transporting) injectResumeContext(
	ctx context.Context,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runnerID string,
	tctx template.Values,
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

func (t *transporting) attachArgv(
	d *spawn.AliasDescriptor,
	tctx template.Values,
) []string {
	if !d.Runtime.Hotswap {
		return nil
	}
	return t.AttachArgv(d, tctx)
}

func (t *transporting) AttachArgv(
	d *spawn.AliasDescriptor,
	tctx template.Values,
) []string {
	selection := modelselection.Selection{Model: tctx.Model, Effort: tctx.Effort, PermissionLevel: tctx.PermissionLevel}
	argv, declared := spawn.APIAttachArgv(d, tctx, t.plan.Steps(d, selection))
	if !declared {
		return nil
	}
	return argv
}
