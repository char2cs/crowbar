package hunk

import "strings"

const (
	hunkMarker  = "@@"
	headerStart = "\n" + hunkMarker + " "
	oldTop      = hunkMarker + " -1"
	newTop      = " +1"
)

func SingleFromTop(text string) bool {
	if strings.Count(text, headerStart) != 1 {
		return false
	}
	_, header, _ := strings.Cut(text, headerStart)
	header, _, _ = strings.Cut(hunkMarker+" "+header, " "+hunkMarker)
	old, added, found := strings.Cut(header, newTop)
	if !found || !startsAtOne(added) {
		return false
	}
	rest, topped := strings.CutPrefix(old, oldTop)
	return topped && startsAtOne(rest)
}

func startsAtOne(rest string) bool {
	return rest == "" || strings.HasPrefix(rest, ",")
}
