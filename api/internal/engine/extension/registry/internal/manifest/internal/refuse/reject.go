package refuse

import (
	"fmt"
)

func Reject(
	key string,
	reason string,
) error {
	return BadPackage{Key: key, Reason: reason}
}

func Rejectf(
	key string,
	format string,
	args ...any,
) error {
	return BadPackage{Key: key, Reason: fmt.Sprintf(format, args...)}
}

func Indexed(
	collection string,
	index int,
	field string,
) string {
	return fmt.Sprintf("%s[%d].%s", collection, index, field)
}

func Element(
	collection string,
	index int,
) string {
	return fmt.Sprintf("%s[%d]", collection, index)
}

func Member(
	owner string,
	field string,
) string {
	return owner + "." + field
}
