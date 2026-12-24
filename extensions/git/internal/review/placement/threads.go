package placement

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

func Anchored(
	files port.Files,
	thread discussion.Thread,
) discussion.Thread {
	if thread.FilePath == "" {
		return thread
	}
	lines := sidesOf(files, thread.FilePath)[thread.Side].Lines()
	thread.Anchor = place.Capture(lines, thread.StartLine, thread.EndLine)
	return thread
}

func Threads(
	files port.Files,
	threads []discussion.Thread,
) []discussion.Thread {
	read := map[string]map[discussion.Side]place.Index{}
	for i, thread := range threads {
		if thread.Anchor == nil {
			continue
		}
		if _, known := read[thread.FilePath]; !known {
			read[thread.FilePath] = sidesOf(files, thread.FilePath)
		}
		threads[i] = moved(thread, read[thread.FilePath][thread.Side])
	}
	return threads
}

func sidesOf(
	files port.Files,
	path string,
) (
	sides map[discussion.Side]place.Index,
) {
	texts, err := files.Texts(path)
	if err != nil {
		return nil
	}
	return split(texts)
}

func split(texts source.Texts) (
	sides map[discussion.Side]place.Index,
) {
	sides = map[discussion.Side]place.Index{}
	if texts.Old != nil {
		sides[discussion.SideLeft] = place.NewIndex(*texts.Old)
	}
	if texts.New != nil {
		sides[discussion.SideRight] = place.NewIndex(*texts.New)
	}
	return sides
}

func moved(
	thread discussion.Thread,
	index place.Index,
) discussion.Thread {
	anchor := *thread.Anchor
	thread.Anchor = nil
	length := len(index.Lines())
	if length == 0 {
		return thread
	}
	found, ok := place.Find(index, anchor, thread.StartLine)
	if !ok {
		return within(thread, length)
	}
	delta := found - thread.StartLine
	thread.StartLine += delta
	thread.EndLine += delta
	thread.LineNumber += delta
	return thread
}

func within(
	thread discussion.Thread,
	last int,
) discussion.Thread {
	thread.StartLine = min(thread.StartLine, last)
	thread.EndLine = min(thread.EndLine, last)
	thread.LineNumber = min(thread.LineNumber, last)
	return thread
}
