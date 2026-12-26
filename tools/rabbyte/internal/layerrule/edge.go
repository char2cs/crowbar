package layerrule

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/policy"
)

func Edge(
	from string,
	to string,
) string {
	if !strings.HasPrefix(to, place.InternalPrefix) {
		return ""
	}
	return policy.Violation(place.Classify(from), place.Classify(to))
}
