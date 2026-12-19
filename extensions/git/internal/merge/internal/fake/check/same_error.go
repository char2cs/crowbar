package check

import (
	"errors"
)

func SameError(
	got error,
	want error,
) bool {
	if want == nil {
		return got == nil
	}
	return errors.Is(got, want)
}
