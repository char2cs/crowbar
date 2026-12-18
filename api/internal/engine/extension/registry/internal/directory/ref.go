package directory

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const (
	versionSeparator = "@"
	majorSeparator   = "."
)

func compatible(
	provision Provision,
	name string,
	version string,
) bool {
	return sameMajor(provision, name, version) &&
		record.Version(provision.Version).Compare(record.Version(version)) >= 0
}

func sameMajor(
	provision Provision,
	name string,
	version string,
) bool {
	return provision.Interface == name && major(provision.Version) == major(version)
}

func major(
	version string,
) string {
	head, _, _ := strings.Cut(version, majorSeparator)
	return head
}

func splitRef(
	ref string,
) (
	name string,
	version string,
	ok bool,
) {
	name, version, ok = strings.Cut(ref, versionSeparator)
	return name, version, ok && name != "" && major(version) != ""
}
