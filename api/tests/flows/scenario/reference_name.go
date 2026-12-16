package scenario

const (
	namePart   = "."
	spacePart  = "space"
	repoPart   = "repo"
	threadPart = "thread"
	hostPart   = "host"
	pathPart   = "path"
	idPart     = "id"
	urlPart    = "url"
	codePart   = "code"
)

func qualified(
	kind string,
	name string,
	field string,
) string {
	return kind + namePart + name + namePart + field
}

func SpacePath(name string) string { return qualified(spacePart, name, pathPart) }

func SpaceID(name string) string { return qualified(spacePart, name, idPart) }

func ThreadID(name string) string { return qualified(threadPart, name, idPart) }

func RepoPath(name string) string { return qualified(repoPart, name, pathPart) }

func HostURL(name string) string { return qualified(hostPart, name, urlPart) }

func HostCode(name string) string { return qualified(hostPart, name, codePart) }

func Workdir() string { return workdirName }

func (s Scenario) referenceNames() (known map[string]struct{}) {
	known = map[string]struct{}{workdirName: {}}
	for _, fixture := range s.Given {
		for _, name := range fixture.referenceNames() {
			known[name] = struct{}{}
		}
	}
	return known
}

func (f Fixture) referenceNames() (names []string) {
	if f.Space != "" {
		names = append(names, SpacePath(f.Space), SpaceID(f.Space))
	}
	if f.Thread != "" {
		names = append(names, ThreadID(f.Thread))
	}
	if f.Repo != nil && f.Repo.Name != "" {
		names = append(names, RepoPath(f.Repo.Name))
	}
	for _, host := range f.Hosts {
		names = append(names, HostURL(host.Name), HostCode(host.Name))
	}
	return names
}
