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
