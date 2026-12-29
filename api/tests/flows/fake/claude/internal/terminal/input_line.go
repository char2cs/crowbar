package terminal

import (
	"context"
	"strings"
	"sync"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/brush"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	widestShown = 60
	foldedPaste = "[Pasted text #1]"
	shellSigil  = "!"
	shellPrefix = "[shell] "
	newLineKey  = "\\"

	StatusQuery  = brush.StatusQuery
	StatusReport = brush.StatusReport
)

type InputLine struct {
	mutex    sync.Mutex
	brush    *brush.Brush
	composer fake.Composer
	typed    string
	draft    utter.Draft
	working  bool
	shown    string
}

func NewInputLine(
	screen *Screen,
	composer fake.Composer,
) *InputLine {
	return &InputLine{brush: brush.New(screen.Paint, composer.Pieces), composer: composer}
}

func (l *InputLine) Settle(
	ctx context.Context,
) error {
	select {
	case <-l.brush.Settle():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *InputLine) reported() {
	l.brush.Answer()
}

func (l *InputLine) Leave(
	draft utter.Draft,
) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.draft = draft
	l.paint()
}

func (l *InputLine) Work() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.working = true
	l.paint()
}

func (l *InputLine) Rest() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.working {
		l.working = false
		l.paint()
	}
}

func (l *InputLine) Type(
	text string,
) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.typed += text
	l.paint()
}

func (l *InputLine) Enter() (
	line string,
	taken bool,
) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	line, l.typed = l.typed, ""
	defer l.paint()
	if continued, found := strings.CutSuffix(line, newLineKey); found {
		l.typed = continued + "\n"
		return "", false
	}
	if suggested := l.composer.Suggests[line]; suggested != "" {
		return suggested, true
	}
	if command, shell := strings.CutPrefix(line, shellSigil); shell {
		return shellPrefix + command, true
	}
	return line, true
}

func (l *InputLine) paint() {
	draft := l.draft
	if l.typed != "" {
		draft = utter.Draft{Text: folded(l.typed)}
	}
	frame := composerFrame(l.composer.Ghost, draft, l.footer())
	if frame == l.shown {
		return
	}
	l.shown = frame
	if l.working {
		l.brush.Redraw(frame)
		return
	}
	l.brush.Paint(frame)
}

func (l *InputLine) footer() string {
	if l.working {
		return workingFooter
	}
	return restingFooter
}

func folded(
	text string,
) string {
	if strings.Contains(text, "\n") || uniseg.StringWidth(text) > widestShown {
		return foldedPaste
	}
	return text
}
