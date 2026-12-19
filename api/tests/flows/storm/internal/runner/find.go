package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func Find(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	runner scene.Runner,
	err error,
) {
	request, err := env.Resolver.Resolve(daemon.V1, "home.thread.get", map[string]any{"projectId": world.SpaceID, "id": world.ThreadID})
	if err != nil {
		return runner, fmt.Errorf("find runner: %w", err)
	}
	found, err := env.Caller.Do(ctx, request)
	if err != nil {
		return runner, fmt.Errorf("find runner: %w", err)
	}
	var live struct {
		ID string `json:"liveRunnerId"`
	}
	if err = found.Data(&live); err != nil || live.ID == "" {
		return runner, fmt.Errorf("find runner: thread %s: %w", world.ThreadID, ErrNoRunner)
	}
	servers, token, err := injected(env.Home, live.ID)
	if err != nil {
		return runner, err
	}
	return scene.Runner{Segid: live.ID, Token: token, Servers: servers}, nil
}

func injected(
	home string,
	segid string,
) (
	servers []string,
	token string,
	err error,
) {
	var config string
	walkErr := filepath.WalkDir(home, func(
		path string,
		entry fs.DirEntry,
		visitErr error,
	) error {
		if visitErr != nil {
			return visitErr
		}
		if isRunnerConfig(path, entry, segid) {
			config = path
			return fs.SkipAll
		}
		return nil
	})
	if walkErr != nil || config == "" {
		return nil, "", fmt.Errorf("find runner: config of %s: %w", segid, errors.Join(ErrNoRunner, walkErr))
	}
	raw, err := os.ReadFile(filepath.Clean(config))
	if err != nil {
		return nil, "", fmt.Errorf("find runner: %w", err)
	}
	var wired struct {
		Servers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &wired); err != nil {
		return nil, "", fmt.Errorf("find runner: %w", err)
	}
	for name, server := range wired.Servers {
		token = strings.TrimPrefix(server.Headers["Authorization"], "Bearer ")
		servers = append(servers, name)
	}
	slices.Sort(servers)
	if token == "" {
		return nil, "", fmt.Errorf("find runner: %s carries no token: %w", config, ErrNoRunner)
	}
	return servers, token, nil
}

func isRunnerConfig(
	path string,
	entry fs.DirEntry,
	segid string,
) bool {
	dir := filepath.Dir(path)
	inRunnersDir := filepath.Base(filepath.Dir(dir)) == runnersDir
	ownedBySegment := strings.HasPrefix(filepath.Base(dir), segid+"-")
	return !entry.IsDir() && entry.Name() == configName && inRunnersDir && ownedBySegment
}

const (
	configName = "mcp.json"
	runnersDir = "runners"
)

var ErrNoRunner = errors.New("storm: the thread has no live runner")
