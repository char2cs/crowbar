package output

import "bytes"

const lineFeed = '\n'

type Lines struct {
	keep int
	each func(line []byte) error
	held []byte
}

func NewLines(
	keep int,
	each func(line []byte) error,
) *Lines {
	return &Lines{keep: keep, each: each}
}

func (l *Lines) Write(data []byte) (
	taken int,
	err error,
) {
	rest := data
	for {
		end := bytes.IndexByte(rest, lineFeed)
		if end < 0 {
			l.hold(rest)
			return len(data), nil
		}
		if err = l.finish(rest[:end]); err != nil {
			return 0, err
		}
		rest = rest[end+1:]
	}
}

func (l *Lines) finish(tail []byte) error {
	if len(l.held) == 0 {
		return l.each(tail[:min(len(tail), l.keep)])
	}
	l.hold(tail)
	line := l.held
	l.held = l.held[:0]
	return l.each(line)
}

func (l *Lines) hold(data []byte) {
	room := l.keep - len(l.held)
	l.held = append(l.held, data[:min(len(data), room)]...)
}
