package forge

import "strings"

func (f *Forge) detect(cwd string) detection {
	if cached, found := f.detections.get(cwd); found {
		return cached
	}
	found := f.probe(cwd)
	ttl := detectMissTTL
	if found.Enabled {
		ttl = detectTTL
	}
	f.detections.put(cwd, found, ttl)
	return found
}

func (f *Forge) probe(cwd string) detection {
	out, err := f.cli.run(newCall(toolGit, cwd, "remote", "get-url", "origin"))
	if err != nil {
		return detection{Kind: KindNone}
	}
	remote := strings.TrimSpace(out)
	kind := KindOf(remote)
	if kind == KindNone {
		return detection{Kind: KindNone}
	}
	_, authErr := f.cli.run(newCall(kind.tool(), cwd, "auth", "status"))
	return detection{Kind: kind, Enabled: authErr == nil, Remote: remote}
}
