package endpoint

import "strings"

const (
	CoreServer      = "crw"
	extensionPrefix = CoreServer + "_"
)

func ExtensionServer(
	id string,
) string {
	return extensionPrefix + id
}

func ExtensionOf(
	server string,
) (
	id string,
	ok bool,
) {
	id, ok = strings.CutPrefix(server, extensionPrefix)
	return id, ok && id != ""
}
