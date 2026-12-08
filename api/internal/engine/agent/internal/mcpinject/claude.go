package mcpinject

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
)

const (
	claudeConfigFile   = "mcp.json"
	claudeConfigFlag   = "--mcp-config"
	claudeTransport    = "http"
	claudeTimeoutMilli = 600000
	bearerPrefix       = "Bearer "
	authorizationKey   = "Authorization"
	allowPrefix        = "mcp__"
	allowSuffix        = "__*"
)

func (i *Injector) claude(
	_ context.Context,
	req Request,
	names []string,
) (
	injection Injection,
	err error,
) {
	base, token, err := i.runnerAccess(req, names)
	if err != nil {
		return Injection{}, err
	}
	servers := make(map[string]claudeServer, len(names))
	allow := make([]string, 0, len(names))
	for _, name := range names {
		servers[name] = claudeEntry(base, req.RunnerID, name, token)
		allow = append(allow, allowPrefix+name+allowSuffix)
	}
	content, err := json.Marshal(map[string]any{"mcpServers": servers})
	if err != nil {
		return Injection{}, fmt.Errorf("mcpinject: claude config: %w", err)
	}
	path := filepath.Join(req.TmpDir, claudeConfigFile)
	if err = writeSecret(path, content); err != nil {
		return Injection{}, err
	}
	return Injection{Args: []string{claudeConfigFlag, path}, Allow: allow}, nil
}

func claudeEntry(
	base string,
	runnerID string,
	name string,
	token string,
) (
	entry claudeServer,
) {
	entry = claudeServer{
		Type:    claudeTransport,
		URL:     serverURL(base, runnerID, name),
		Headers: map[string]string{authorizationKey: bearerPrefix + token},
	}
	if name == coreServer {
		entry.AlwaysLoad = true
		return entry
	}
	entry.Timeout = claudeTimeoutMilli
	return entry
}
