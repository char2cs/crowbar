package place

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

func Find(
	index Index,
	anchor discussion.Anchor,
	start int,
) (
	found int,
	ok bool,
) {
	body := bodyOf(anchor)
	around := slices.Concat(body, contextOf(anchor))
	if found, ok = index.nearest(around, start); ok {
		return found, true
	}
	if !slices.ContainsFunc(body, tellsApart) {
		return 0, false
	}
	return index.nearest(body, start)
}

func bodyOf(anchor discussion.Anchor) (body []wanted) {
	for i, text := range anchor.Lines {
		if anchor.Omitted > 0 && i >= keptAtEachEnd {
			body = append(body, wanted{offset: i + anchor.Omitted, text: text})
			continue
		}
		body = append(body, wanted{offset: i, text: text})
	}
	return body
}

func contextOf(anchor discussion.Anchor) (around []wanted) {
	for i, text := range anchor.Before {
		around = append(around, wanted{offset: i - len(anchor.Before), text: text})
	}
	length := len(anchor.Lines) + anchor.Omitted
	for i, text := range anchor.After {
		around = append(around, wanted{offset: length + i, text: text})
	}
	return around
}

func tellsApart(line wanted) bool {
	text := strings.TrimSpace(line.text)
	return text != "" && text != "{" && text != "}"
}

func (i Index) nearest(
	pattern []wanted,
	start int,
) (
	found int,
	ok bool,
) {
	rarest := i.rarest(pattern)
	for _, seen := range i.at[rarest.text] {
		at := seen - rarest.offset
		closer := !ok || distance(at+1, start) < distance(found, start)
		if closer && matches(i.lines, pattern, at) {
			found, ok = at+1, true
		}
	}
	return found, ok
}

func (i Index) rarest(pattern []wanted) wanted {
	seldomer := func(
		a wanted,
		b wanted,
	) int {
		return len(i.at[a.text]) - len(i.at[b.text])
	}
	return slices.MinFunc(pattern, seldomer)
}

func distance(
	from int,
	to int,
) int {
	return max(from-to, to-from)
}

func matches(
	lines []string,
	pattern []wanted,
	at int,
) bool {
	return !slices.ContainsFunc(pattern, func(line wanted) bool {
		index := at + line.offset
		outside := index < 0 || index >= len(lines)
		return outside || lines[index] != line.text
	})
}
