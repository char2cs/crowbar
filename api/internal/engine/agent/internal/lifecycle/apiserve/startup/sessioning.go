package startup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const promptEvent = "prompt"

type sessioning struct {
	conns  registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	losses runnerdep.Losses
}

func NewSession(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	losses runnerdep.Losses,
) Session {
	return &sessioning{conns: conns, losses: losses}
}

func (s *sessioning) Establish(
	ctx context.Context,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runnerID string,
	providerID string,
	tctx template.Values,
) (
	sessionID string,
	err error,
) {
	values, err := sessionValues(tctx)
	if err != nil {
		return "", err
	}
	established, err := conn.Driver.EstablishSession(ctx, promptEvent, values)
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
	err error,
) {
	servers, err := serversValue(tctx.Tools.Servers)
	if err != nil {
		return nil, err
	}
	values = map[string]string{
		spawnarg.ServersValue: servers,
		"session_id":          tctx.Session,
		"cwd":                 tctx.Cwd,
		"context":             tctx.Context,
		"crowbar":             tctx.CrowbarBin,
		"relay_id":            tctx.RelayID,
		"daemon_host":         tctx.DaemonHost,
		"crowbar_home":        tctx.CrowbarHome,
	}
	for name, value := range tctx.PermissionVars {
		values["permission."+name] = value
	}
	for name, value := range tctx.ModelParts {
		values["model."+name] = value
	}
	return values, nil
}

func serversValue(
	servers []mcpinject.Shim,
) (
	encoded string,
	err error,
) {
	if servers == nil {
		servers = []mcpinject.Shim{}
	}
	raw, err := json.Marshal(servers)
	if err != nil {
		return "", fmt.Errorf("lifecycle: api transport: encode the tool servers: %w", err)
	}
	return string(raw), nil
}
