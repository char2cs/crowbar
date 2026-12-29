package terminal

import (
	"bufio"
	"io"
	"strings"
)

const (
	pasteOpen  = "\x1b[200~"
	pasteClose = "\x1b[201~"
	submitKey  = '\r'
	escapeKey  = '\x1b'
)

func NewComposerInput(
	source io.Reader,
	line *InputLine,
) (
	input *Input,
) {
	input = &Input{line: line, typed: newBacklog(), interrupts: make(chan struct{}, 1)}
	go input.pumpComposer(bufio.NewReader(source))
	return input
}

func (i *Input) pumpComposer(
	reader *bufio.Reader,
) {
	defer i.typed.end()
	defer i.line.brush.End()
	var typed strings.Builder
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			return
		}
		if standaloneEscape(r, reader, typed.String()) {
			i.Interrupt()
			continue
		}
		typed.WriteRune(r)
		text := typed.String()
		if words, found := strings.CutSuffix(text, StatusReport); found {
			typed.Reset()
			typed.WriteString(words)
			i.line.reported()
			continue
		}
		if strings.HasSuffix(text, pasteClose) {
			typed.Reset()
			i.line.Type(pasteBody(text))
			continue
		}
		pasting := strings.Contains(text, pasteOpen)
		if r == submitKey && !pasting {
			typed.Reset()
			i.line.Type(strings.TrimSuffix(text, string(submitKey)))
			i.enter(reader)
		}
	}
}

func (i *Input) enter(
	reader *bufio.Reader,
) {
	i.skipReports(reader)
	if reader.Buffered() > 0 {
		return
	}
	line, taken := i.line.Enter()
	if !taken {
		return
	}
	if listener := i.listener.Load(); listener != nil {
		(*listener)(line)
	}
	i.typed.push(line)
}

func (i *Input) skipReports(
	reader *bufio.Reader,
) {
	for reader.Buffered() >= len(StatusReport) {
		next, err := reader.Peek(len(StatusReport))
		if err != nil || string(next) != StatusReport {
			return
		}
		if _, err = reader.Discard(len(StatusReport)); err != nil {
			return
		}
		i.line.reported()
	}
}

func pasteBody(
	text string,
) string {
	_, body, _ := strings.Cut(strings.TrimSuffix(text, pasteClose), pasteOpen)
	return body
}

func (i *Input) Interrupt() {
	select {
	case i.interrupts <- struct{}{}:
	default:
	}
}

func standaloneEscape(
	r rune,
	reader *bufio.Reader,
	typed string,
) bool {
	if r != escapeKey {
		return false
	}
	if reader.Buffered() > 0 {
		return false
	}
	return !strings.Contains(typed, pasteOpen)
}
