package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const promptEvent = "prompt"

type ApiserveSession struct {
	conns  *RunnerConns
	losses *ResumeLosses
}

func NewApiserveSession(
	conns *RunnerConns,
	losses *ResumeLosses,
) *ApiserveSession {
	return &ApiserveSession{conns: conns, losses: losses}
}

func (s *ApiserveSession) Establish(
	ctx context.Context,
	conn *RunnerConn,
	runnerID string,
	providerID string,
	tctx model.TemplateCtx,
) (
	sessionID string,
	err error,
) {
	established, err := conn.Driver.EstablishSession(ctx, promptEvent, sessionValues(tctx))
	if err == nil {
		return established["session_id"], nil
	}
	slog.WarnContext(ctx, "lifecycle: api transport: establish session", "err", err, "runner_id", runnerID)
	if errors.Is(err, protocol.ErrApidriverSessionLost) {
		s.losses.LoseRefused(ctx, tctx.ChatID, providerID, tctx.Session, err.Error(), runnerID)
	}
	s.conns.Drop(runnerID)
	return "", fmt.Errorf("lifecycle: api transport: establish session: %w", err)
}

func sessionValues(
	tctx model.TemplateCtx,
) (
	values map[string]string,
) {
	values = map[string]string{
		"session_id":       tctx.Session,
		"cwd":              tctx.Cwd,
		"context":          tctx.Context,
		"crowbar":          tctx.CrowbarBin,
		"relay_id":         tctx.RelayID,
		"relay_token_file": tctx.RelayTokenFile(),
		"daemon_host":      tctx.DaemonHost,
		"crowbar_home":     tctx.CrowbarHome,
	}
	for name, value := range tctx.PermissionVars {
		values["permission."+name] = value
	}
	for name, value := range tctx.ModelParts {
		values["model."+name] = value
	}
	return values
}
