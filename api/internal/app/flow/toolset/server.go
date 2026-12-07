package toolset

import "strings"

const (
	CoreServer      = "crw"
	extensionPrefix = CoreServer + "_"
)

func extensionServer(
	id string,
) string {
	return extensionPrefix + id
}

func extensionOf(
	server string,
) (
	id string,
	ok bool,
) {
	id, ok = strings.CutPrefix(server, extensionPrefix)
	return id, ok && id != ""
}
