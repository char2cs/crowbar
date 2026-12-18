package record

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
)

func ListThreads(
	rec Records,
	owner string,
) (
	threads []discussion.Thread,
	err error,
) {
	keys, err := rec.Reader.List(ownerPrefix(owner))
	if err != nil {
		return nil, fmt.Errorf("review: list %s: %w", owner, err)
	}
	threads = []discussion.Thread{}
	for _, key := range keys {
		threads, err = appendThread(rec, owner, key, threads)
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(threads, compareThreads)
	return threads, nil
}

func appendThread(
	rec Records,
	owner string,
	key string,
	threads []discussion.Thread,
) (
	appended []discussion.Thread,
	err error,
) {
	if !isThreadKey(owner, key) {
		return threads, nil
	}
	entry, found, err := rec.Reader.Get(key)
	if err != nil {
		return nil, fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return threads, nil
	}
	thread, err := Decode[discussion.Thread](key, entry.Value)
	if err != nil {
		return nil, err
	}
	if thread.Messages == nil {
		thread.Messages = []discussion.Message{}
	}
	return append(threads, *thread), nil
}

func compareThreads(
	left discussion.Thread,
	right discussion.Thread,
) int {
	return cmp.Or(left.CreatedAt.Compare(right.CreatedAt), strings.Compare(left.ID, right.ID))
}

func NeedingAttention(threads []discussion.Thread) []discussion.Thread {
	return slices.DeleteFunc(slices.Clone(threads), func(thread discussion.Thread) bool {
		return !thread.NeedsAttention()
	})
}
