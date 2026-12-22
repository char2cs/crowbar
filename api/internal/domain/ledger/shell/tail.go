package shell

import (
	"slices"
	"strings"
)

const TailBytes = 2048

func Tail(out string) string {
	out = strings.TrimRight(out, "\n")
	if len(out) <= TailBytes {
		return out
	}
	out = out[len(out)-TailBytes:]
	out = strings.ToValidUTF8(out, "")
	if i := strings.IndexByte(out, '\n'); i >= 0 && i < len(out)-1 {
		return out[i+1:]
	}
	return out
}

func StatusEnds(status string) bool {
	return slices.Contains([]string{Finished, Failed, Stopped}, status)
}
