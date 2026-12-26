package arrange

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

const (
	NamePart   = "."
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
	class string,
	name string,
	field string,
) string {
	return class + NamePart + name + NamePart + field
}

func SpacePath(name string) string { return qualified(spacePart, name, pathPart) }

func SpaceID(name string) string { return qualified(spacePart, name, idPart) }

func ThreadID(name string) string { return qualified(threadPart, name, idPart) }

func RepoPath(name string) string { return qualified(repoPart, name, pathPart) }

func HostURL(name string) string { return qualified(hostPart, name, urlPart) }

func HostCode(name string) string { return qualified(hostPart, name, codePart) }

func Workdir() string { return kind.WorkdirName }
