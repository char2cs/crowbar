package gitlab

import (
	"strconv"
	"strings"
)

const (
	hunkMark    = "@@ "
	addedMark   = "+"
	removedMark = "-"
	keptMark    = " "
	hunkRanges  = 2
)

func commentable(diff string) (oldLines map[int]int) {
	oldLines = map[int]int{}
	old, current := 0, 0
	for line := range strings.SplitSeq(diff, "\n") {
		switch {
		case strings.HasPrefix(line, hunkMark):
			old, current = hunkStarts(line)
		case strings.HasPrefix(line, addedMark):
			oldLines[current] = 0
			current++
		case strings.HasPrefix(line, removedMark):
			old++
		case strings.HasPrefix(line, keptMark):
			oldLines[current] = old
			old, current = old+1, current+1
		}
	}
	return oldLines
}

func hunkStarts(header string) (
	old int,
	current int,
) {
	ranges := strings.Fields(strings.TrimPrefix(header, hunkMark))
	if len(ranges) < hunkRanges {
		return 0, 0
	}
	return start(ranges[0]), start(ranges[1])
}

func start(span string) int {
	number, _, _ := strings.Cut(strings.TrimLeft(span, addedMark+removedMark), ",")
	line, err := strconv.Atoi(number)
	if err != nil {
		return 0
	}
	return line
}
