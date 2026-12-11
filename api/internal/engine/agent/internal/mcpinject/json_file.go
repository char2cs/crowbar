package mcpinject

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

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
	req Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	injection Injection,
	err error,
) {
	base, token, err := i.runnerAccess(req, names)
	if err != nil {
		return Injection{}, err
	}
	servers := make(map[string]jsonServer, len(names))
	allow := make([]string, 0, len(names))
	for _, name := range names {
		servers[name] = jsonEntry(wire, base, req.RunnerID, name, token)
		allow = append(allow, wire.AllowPrefix+name+wire.AllowSuffix)
	}
	content, err := json.Marshal(map[string]any{jsonServersKey: servers})
	if err != nil {
		return Injection{}, fmt.Errorf("mcpinject: json config: %w", err)
	}
	path := filepath.Join(req.TmpDir, wire.File)
	if err = writeSecret(path, content); err != nil {
		return Injection{}, err
	}
	return Injection{Args: []string{wire.Flag, path}, Allow: allow}, nil
}

func jsonEntry(
	wire descriptor.MCPWireSpec,
	base string,
	runnerID string,
	name string,
	token string,
) (
	entry jsonServer,
) {
	entry = jsonServer{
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
