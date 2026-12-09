package review

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

func listThreads(
	rec records,
	owner string,
) (
	threads []Thread,
	err error,
) {
	keys, err := rec.reader.List(ownerPrefix(owner))
	if err != nil {
		return nil, fmt.Errorf("review: list %s: %w", owner, err)
	}
	threads = []Thread{}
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
	rec records,
	owner string,
	key string,
	threads []Thread,
) (
	appended []Thread,
	err error,
) {
	if !isThreadKey(owner, key) {
		return threads, nil
	}
	entry, found, err := rec.reader.Get(key)
	if err != nil {
		return nil, fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return threads, nil
	}
	thread, err := decode[Thread](key, entry.Value)
	if err != nil {
		return nil, err
	}
	if thread.Messages == nil {
		thread.Messages = []Message{}
	}
	return append(threads, *thread), nil
}

func compareThreads(
	left Thread,
	right Thread,
) int {
	return cmp.Or(left.CreatedAt.Compare(right.CreatedAt), strings.Compare(left.ID, right.ID))
}

func needingAttention(threads []Thread) []Thread {
	return slices.DeleteFunc(slices.Clone(threads), func(thread Thread) bool {
		return !thread.needsAttention()
	})
}
