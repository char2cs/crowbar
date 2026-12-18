package inject

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/server"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	jsonServersKey   = "mcpServers"
	bearerPrefix     = "Bearer "
	authorizationKey = "Authorization"
	millisPerSecond  = 1000
)

func (i *Injector) jsonFile(
	_ context.Context,
	req spec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	injection spec.Injection,
	err error,
) {
	base, token, err := i.runnerAccess(req, names)
	if err != nil {
		return spec.Injection{}, err
	}
	servers := make(map[string]server.JsonServer, len(names))
	allow := make([]string, 0, len(names))
	for _, name := range names {
		servers[name] = jsonEntry(wire, base, req.RunnerID, name, token)
		allow = append(allow, wire.AllowPrefix+name+wire.AllowSuffix)
	}
	content, err := json.Marshal(map[string]any{jsonServersKey: servers})
	if err != nil {
		return spec.Injection{}, fmt.Errorf("mcpinject: json config: %w", err)
	}
	path := filepath.Join(req.TmpDir, wire.File)
	if err = secret.WriteSecret(path, content); err != nil {
		return spec.Injection{}, err
	}
	return spec.Injection{Args: []string{wire.Flag, path}, Allow: allow}, nil
}

func jsonEntry(
	wire descriptor.MCPWireSpec,
	base string,
	runnerID string,
	name string,
	token string,
) (
	entry server.JsonServer,
) {
	entry = server.JsonServer{
		Type:    wire.Transport,
		URL:     serverURL(base, runnerID, name),
		Headers: map[string]string{authorizationKey: bearerPrefix + token},
	}
	if name == coreServer {
		entry.AlwaysLoad = true
		return entry
	}
	entry.Timeout = wire.ToolTimeoutSec * millisPerSecond
	return entry
}
