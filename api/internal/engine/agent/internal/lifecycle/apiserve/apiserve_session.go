package apiserve

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const promptEvent = "prompt"

type Session interface {
	Establish(
		ctx context.Context,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		runnerID string,
		providerID string,
		tctx template.Values,
	) (
		sessionID string,
		err error,
	)
}

type session struct {
	conns  registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	losses runnerdep.Losses
}

func NewSession(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	losses runnerdep.Losses,
) Session {
	return &session{conns: conns, losses: losses}
}

func (s *session) Establish(
	ctx context.Context,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runnerID string,
	providerID string,
	tctx template.Values,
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
	tctx template.Values,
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
