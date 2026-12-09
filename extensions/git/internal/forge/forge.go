package forge

import "fmt"

type Forge struct {
	cli        *cliRunner
	debug      Debugger
	detections *ttlCache[detection]
	protected  *ttlCache[[]string]
}

func New(deps Deps) *Forge {
	return &Forge{
		cli:        newCLIRunner(deps.Exec),
		debug:      deps.Debug,
		detections: newTTLCache[detection](deps.Clock, cacheCapacity),
		protected:  newTTLCache[[]string](deps.Clock, cacheCapacity),
	}
}

func (f *Forge) Capability(cwd string) Capability {
	found := f.detect(cwd)
	return Capability{Kind: found.Kind, Enabled: found.Enabled}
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
	state State,
	err error,
) {
	found, forgeClient, ok := f.enabled(cwd)
	if !ok {
		return State{}, nil
	}
	protected, err := f.isProtected(found, forgeClient.repo, cwd, branch)
	if err != nil {
		return State{}, fmt.Errorf("forge: poll: protected: %w", err)
	}
	pr, err := forgeClient.pulls.PullRequestForBranch(cwd, branch)
	if err != nil {
		f.debug.Debug(fmt.Sprintf("forge: pr lookup failed for %s: %v", branch, err))
	}
	return State{Protected: protected, PR: pr}, nil
}

func (f *Forge) OpenPullRequests(cwd string) []PRLink {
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
	found detection,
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
