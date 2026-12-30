package hide

import (
	"bytes"
	"strconv"
)

const (
	escapeSign   = '%'
	escapeLength = 3
	spaceSign    = '+'
	lineBreaks   = 2
	hexBase      = 16
)

type pattern []byte

func (p pattern) at(
	data []byte,
) (
	length int,
	state found,
) {
	if bytes.HasPrefix(data, p) {
		return len(p), present
	}
	if bytes.HasPrefix(p, data) {
		return 0, partial
	}
	for index, want := range p {
		length += breaksAt(data[length:], index, want)
		step, state := symbol(data[length:], want)
		if state != present {
			return 0, state
		}
		length += step
	}
	return length, present
}

func breaksAt(
	data []byte,
	index int,
	want byte,
) (
	length int,
) {
	if index == 0 {
		return 0
	}
	for length < min(lineBreaks, len(data)) && skipped(data[length], want) {
		length++
	}
	return length
}

func skipped(
	b byte,
	want byte,
) bool {
	return b != want && isBreak(b)
}

func isBreak(
	b byte,
) bool {
	return b == '\r' || b == '\n'
}

func symbol(
	data []byte,
	want byte,
) (
	length int,
	state found,
) {
	if len(data) == 0 {
		return 0, partial
	}
	if data[0] == escapeSign {
		return escaped(data, want)
	}
	spaced := data[0] == spaceSign && want == ' '
	if data[0] == want || spaced {
		return 1, present
	}
	return 0, absent
}

func escaped(
	data []byte,
	want byte,
) (
	length int,
	state found,
) {
	if len(data) < escapeLength {
		return 0, partial
	}
	value, err := strconv.ParseUint(string(data[1:escapeLength]), hexBase, bitsPerByte)
	if err == nil && byte(value) == want {
		return escapeLength, present
	}
	if want == escapeSign {
		return 1, present
	}
	return 0, absent
}
