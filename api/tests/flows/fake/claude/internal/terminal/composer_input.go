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
) (
	input *Input,
) {
	input = &Input{lines: make(chan string, queueDepth), interrupts: make(chan struct{}, 1)}
	go input.pumpComposer(bufio.NewReader(source))
	return input
}

func (i *Input) pumpComposer(
	reader *bufio.Reader,
) {
	defer close(i.lines)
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
		if strings.HasSuffix(text, pasteClose) {
			typed.Reset()
			typed.WriteString(pasteBody(text))
			continue
		}
		pasting := strings.Contains(text, pasteOpen)
		if r == submitKey && !pasting {
			i.lines <- strings.TrimSuffix(text, string(submitKey))
			typed.Reset()
		}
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
