package forge

import (
	"fmt"
	"slices"
	"strings"
	forgecache "time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/cache"
	forgekind "github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type remote struct {
	cli        run.Caller
	debug      port.Debugger
	detections cache.TtlCache[forgekind.Detection]
	protected  cache.TtlCache[[]string]
}

func New(deps Deps) Forge {
	return &remote{
		cli:        run.NewCLIRunner(deps.Exec),
		debug:      deps.Debug,
		detections: cache.NewTTLCache[forgekind.Detection](deps.Clock, cache.Capacity),
		protected:  cache.NewTTLCache[[]string](deps.Clock, cache.Capacity),
	}
}

func (f *remote) Capability(cwd string) forgekind.Capability {
	found := f.detect(cwd)
	return forgekind.Capability{Kind: found.Kind, Enabled: found.Enabled}
}

func (f *remote) ProtectedBranches(cwd string) []string {
	found, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return defaultProtected()
	}
	branches, err := f.protectedOf(found, forgeClient.repo, cwd)
	if err != nil {
		return defaultProtected()
	}
	return branches
}

func (f *remote) PollOnView(
	cwd string,
	branch string,
) (
	state forgepull.State,
	err error,
) {
	found, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return forgepull.State{Protected: slices.Contains(defaultProtected(), branch)}, nil
	}
	protected, err := f.isProtected(found, forgeClient.repo, cwd, branch)
	if err != nil {
		return forgepull.State{}, fmt.Errorf("forge: poll: protected: %w", err)
	}
	pr, err := forgeClient.pulls.PullRequestForBranch(cwd, branch)
	if err != nil {
		f.debug.Debug(fmt.Sprintf("forge: pr lookup failed for %s: %v", branch, err))
	}
	return forgepull.State{Protected: protected, PR: pr}, nil
}

func (f *remote) OpenPullRequests(cwd string) []forgepull.PRLink {
	_, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return nil
	}
	open, err := forgeClient.pulls.OpenPullRequests(cwd)
	if err != nil {
		return nil
	}
	return open
}

func (f *remote) OwnerAvatarURL(cwd string) string {
	_, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return ""
	}
	url, err := forgeClient.repo.OwnerAvatarURL(cwd)
	if err != nil {
		return ""
	}
	return url
}

func (f *remote) enabled(cwd string) (
	found forgekind.Detection,
	forgeClient client,
	ok bool,
) {
	found = f.detect(cwd)
	if !found.Enabled {
		return found, client{}, false
	}
	forgeClient, ok = newClient(f.cli, found)
	return found, forgeClient, ok
}

func (f *remote) detect(cwd string) forgekind.Detection {
	if cached, found := f.detections.Get(cwd); found {
		return cached
	}
	found := f.probe(cwd)
	ttl := forgecache.Minute
	if found.Enabled {
		ttl = cache.DetectTTL
	}
	f.detections.Put(cwd, found, ttl)
	return found
}

func (f *remote) probe(cwd string) forgekind.Detection {
	out, err := f.cli.Run(run.NewCall(run.ToolGit, cwd, "remote", "get-url", "origin"))
	if err != nil {
		return forgekind.Detection{Kind: forgekind.None}
	}
	remote := strings.TrimSpace(out)
	kind := forgekind.Of(remote)
	if kind == forgekind.None {
		return forgekind.Detection{Kind: forgekind.None}
	}
	_, authErr := f.cli.Run(run.NewCall(kind.Tool(), cwd, "auth", "status"))
	return forgekind.Detection{Kind: kind, Enabled: authErr == nil, Remote: remote}
}

func defaultProtected() []string {
	return []string{"main", "develop", "master"}
}

func (f *remote) protectedOf(
	found forgekind.Detection,
	reader port.RepoReader,
	cwd string,
) (
	branches []string,
	err error,
) {
	if cached, hit := f.protected.Get(found.Remote); hit {
		return cached, nil
	}
	branches, err = reader.ProtectedBranches(cwd)
	if err != nil {
		return nil, err
	}
	f.protected.Put(found.Remote, branches, cache.ProtectedTTL)
	return branches, nil
}

func (f *remote) isProtected(
	found forgekind.Detection,
	reader port.RepoReader,
	cwd string,
	branch string,
) (
	protected bool,
	err error,
) {
	branches, err := f.protectedOf(found, reader, cwd)
	if err != nil {
		return false, err
	}
	return slices.Contains(branches, branch), nil
}
