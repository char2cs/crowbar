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
	cli       run.Caller
	debug     port.Debugger
	remotes   cache.TtlCache[string]
	signedIn  cache.TtlCache[bool]
	protected cache.TtlCache[[]string]
}

func New(deps Deps) Forge {
	return &remote{
		cli:       run.NewCLIRunner(deps.Exec),
		debug:     deps.Debug,
		remotes:   cache.NewTTLCache[string](deps.Clock, cache.Capacity),
		signedIn:  cache.NewTTLCache[bool](deps.Clock, cache.Capacity),
		protected: cache.NewTTLCache[[]string](deps.Clock, cache.Capacity),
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
	return forgepull.State{Protected: protected, Answered: err == nil, PR: pr}, nil
}

func (f *remote) Survey(cwd string) (
	survey forgepull.Survey,
	err error,
) {
	found, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return forgepull.Survey{Protected: defaultProtected()}, nil
	}
	survey.Protected, err = f.protectedOf(found, forgeClient.repo, cwd)
	if err != nil {
		return forgepull.Survey{}, fmt.Errorf("forge: survey: protected: %w", err)
	}
	survey.Open, err = forgeClient.pulls.OpenPullRequests(cwd)
	if err != nil {
		return forgepull.Survey{}, fmt.Errorf("forge: survey: open pull requests: %w", err)
	}
	survey.Answered = true
	return survey, nil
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
	origin := f.originOf(cwd)
	kind := forgekind.Of(origin)
	if kind == forgekind.None {
		return forgekind.Detection{Kind: forgekind.None}
	}
	return forgekind.Detection{Kind: kind, Enabled: f.authenticated(kind.Tool(), cwd), Remote: origin}
}

func (f *remote) originOf(cwd string) (origin string) {
	if cached, found := f.remotes.Get(cwd); found {
		return cached
	}
	out, err := f.cli.Run(run.NewCall(run.ToolGit, cwd, "remote", "get-url", "origin"))
	if err != nil {
		f.remotes.Put(cwd, "", forgecache.Minute)
		return ""
	}
	origin = strings.TrimSpace(out)
	f.remotes.Put(cwd, origin, cache.DetectTTL)
	return origin
}

func (f *remote) authenticated(
	tool string,
	cwd string,
) (signedIn bool) {
	if cached, found := f.signedIn.Get(tool); found {
		return cached
	}
	_, err := f.cli.Run(run.NewCall(tool, cwd, "auth", "status"))
	if err != nil {
		f.signedIn.Put(tool, false, forgecache.Minute)
		return false
	}
	f.signedIn.Put(tool, true, cache.DetectTTL)
	return true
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
