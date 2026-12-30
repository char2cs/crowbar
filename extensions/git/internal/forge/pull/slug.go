package pull

import (
	"fmt"
	"strings"
)

const (
	sshPrefix = "git@"
	schemeSep = "://"
	gitSuffix = ".git"
)

func SlugFromURL(remote string) (
	slug string,
	err error,
) {
	remote = strings.TrimSuffix(remote, gitSuffix)
	if strings.HasPrefix(remote, sshPrefix) {
		if _, path, found := strings.Cut(remote, ":"); found {
			return path, nil
		}
	}
	if _, rest, found := strings.Cut(remote, schemeSep); found {
		if _, path, hasPath := strings.Cut(rest, "/"); hasPath {
			return path, nil
		}
	}
	return "", fmt.Errorf("unrecognised remote URL format: %q", remote)
}

func HostFromURL(remote string) string {
	rest, scp := strings.CutPrefix(remote, sshPrefix)
	if scp {
		host, _, _ := strings.Cut(rest, ":")
		return canonical(host)
	}
	_, rest, found := strings.Cut(remote, schemeSep)
	if !found {
		return ""
	}
	authority, _, _ := strings.Cut(rest, "/")
	host := authority[strings.LastIndex(authority, "@")+1:]
	host, _, _ = strings.Cut(host, ":")
	return canonical(host)
}

func canonical(host string) string {
	for _, known := range []string{"github.com", "gitlab.com"} {
		if strings.HasPrefix(host, known+"-") {
			return known
		}
	}
	return host
}
