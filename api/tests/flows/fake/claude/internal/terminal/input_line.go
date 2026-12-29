package terminal

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	widestShown = 60
	foldedPaste = "[Pasted text #1]"
	shellSigil  = "!"
	shellPrefix = "[shell] "
	newLineKey  = "\\"

	workingFooter = "esc to interrupt"
	footerFmt     = "\x1b7\x1b[B\r\x1b[2K  %s\x1b8"
	FooterRow     = "\r\n\x1b[A"

	StatusQuery  = "\x1b[5n"
	StatusReport = "\x1b[?0n"
)

type InputLine struct {
	mutex    sync.Mutex
	screen   *Screen
	composer fake.Composer
	typed    string
	draft    utter.Draft
	working  bool
	shown    string
	settling settling
}

func NewInputLine(
	screen *Screen,
	composer fake.Composer,
) *InputLine {
	return &InputLine{screen: screen, composer: composer}
}

func (l *InputLine) Settle(
	ctx context.Context,
) error {
	answered := l.settling.ask()
	l.screen.Paint(StatusQuery)
	select {
	case <-answered:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *InputLine) reported() {
	l.settling.answer()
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
	row := composerRow(l.composer.Ghost, draft)
	if l.composer.AnnouncesOn != nil {
		row += l.footer()
	}
	if row == l.shown {
		return
	}
	l.shown = row
	l.screen.Paint(row)
}

func (l *InputLine) footer() string {
	if l.working {
		return fmt.Sprintf(footerFmt, workingFooter)
	}
	return fmt.Sprintf(footerFmt, "")
}

func folded(
	text string,
) string {
	if strings.Contains(text, "\n") || uniseg.StringWidth(text) > widestShown {
		return foldedPaste
	}
	return text
}

type settling struct {
	mutex   sync.Mutex
	waiting []chan struct{}
}

func (s *settling) ask() (answered <-chan struct{}) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	asked := make(chan struct{})
	s.waiting = append(s.waiting, asked)
	return asked
}

func (s *settling) answer() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.waiting) == 0 {
		return
	}
	close(s.waiting[0])
	s.waiting = s.waiting[1:]
}
