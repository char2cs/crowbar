package forge

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/cache"
	forgekind "github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type Forge struct {
	cli        *run.CliRunner
	debug      port.Debugger
	detections *cache.TtlCache[forgekind.Detection]
	protected  *cache.TtlCache[[]string]
}

func New(deps Deps) *Forge {
	return &Forge{
		cli:        run.NewCLIRunner(deps.Exec),
		debug:      deps.Debug,
		detections: cache.NewTTLCache[forgekind.Detection](deps.Clock, cache.CacheCapacity),
		protected:  cache.NewTTLCache[[]string](deps.Clock, cache.CacheCapacity),
	}
}

func (f *Forge) Capability(cwd string) forgekind.Capability {
	found := f.detect(cwd)
	return forgekind.Capability{Kind: found.Kind, Enabled: found.Enabled}
}

func (f *Forge) ProtectedBranches(cwd string) []string {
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

func (f *Forge) PollOnView(
	cwd string,
	branch string,
) (
	state forgepull.State,
	err error,
) {
	found, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return forgepull.State{}, nil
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

func (f *Forge) OpenPullRequests(cwd string) []forgepull.PRLink {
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

func (f *Forge) OwnerAvatarURL(cwd string) string {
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

func (f *Forge) enabled(cwd string) (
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

func (f *Forge) detect(cwd string) forgekind.Detection {
	if cached, found := f.detections.Get(cwd); found {
		return cached
	}
	found := f.probe(cwd)
	ttl := cache.DetectMissTTL
	if found.Enabled {
		ttl = cache.DetectTTL
	}
	f.detections.Put(cwd, found, ttl)
	return found
}

func (f *Forge) probe(cwd string) forgekind.Detection {
	out, err := f.cli.Run(run.NewCall(run.ToolGit, cwd, "remote", "get-url", "origin"))
	if err != nil {
		return forgekind.Detection{Kind: forgekind.KindNone}
	}
	remote := strings.TrimSpace(out)
	kind := forgekind.KindOf(remote)
	if kind == forgekind.KindNone {
		return forgekind.Detection{Kind: forgekind.KindNone}
	}
	_, authErr := f.cli.Run(run.NewCall(kind.Tool(), cwd, "auth", "status"))
	return forgekind.Detection{Kind: kind, Enabled: authErr == nil, Remote: remote}
}

func defaultProtected() []string {
	return []string{"main", "develop", "master"}
}

func (f *Forge) protectedOf(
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

func (f *Forge) isProtected(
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
