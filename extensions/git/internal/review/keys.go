package review

import "strings"

const (
	keyRoot       = "review/"
	keySeparator  = "/"
	viewedSegment = "viewed"
)

func ownerPrefix(owner string) string {
	return keyRoot + owner + keySeparator
}

func threadKey(
	owner string,
	id string,
) string {
	return ownerPrefix(owner) + id
}

func viewedKey(owner string) string {
	return ownerPrefix(owner) + viewedSegment
}

func isThreadID(id string) bool {
	reserved := id == "" || id == viewedSegment
	return !reserved && !strings.Contains(id, keySeparator)
}

func isThreadKey(
	owner string,
	key string,
) bool {
	id, underOwner := strings.CutPrefix(key, ownerPrefix(owner))
	return underOwner && isThreadID(id)
}
