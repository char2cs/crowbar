package procenv

import "strings"

func LookupEnv(
	environ []string,
	name string,
) (
	value string,
	found bool,
) {
	prefix := name + "="
	for index := len(environ) - 1; index >= 0; index-- {
		if strings.HasPrefix(environ[index], prefix) {
			return strings.TrimPrefix(environ[index], prefix), true
		}
	}
	return "", false
}
