package manifest

import (
	"fmt"
)

func reject(
	key string,
	reason string,
) error {
	return BadPackage{Key: key, Reason: reason}
}

func rejectf(
	key string,
	format string,
	args ...any,
) error {
	return BadPackage{Key: key, Reason: fmt.Sprintf(format, args...)}
}

func indexed(
	collection string,
	index int,
	field string,
) string {
	return fmt.Sprintf("%s[%d].%s", collection, index, field)
}

func element(
	collection string,
	index int,
) string {
	return fmt.Sprintf("%s[%d]", collection, index)
}

func member(
	owner string,
	field string,
) string {
	return owner + "." + field
}
