package tally

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Counts map[string]int64

func (c Counts) Add(
	o Counts,
) {
	for label, n := range o {
		c[label] += n
	}
}

func (c Counts) Text() string {
	labels := slices.Sorted(maps.Keys(c))
	pairs := make([]string, 0, len(labels))
	for _, label := range labels {
		pairs = append(pairs, label+"="+strconv.FormatInt(c[label], 10))
	}
	return strings.Join(pairs, " ")
}
