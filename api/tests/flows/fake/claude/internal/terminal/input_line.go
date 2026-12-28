package terminal

import (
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
)

type InputLine struct {
	mutex    sync.Mutex
	screen   *Screen
	composer fake.Composer
	typed    string
	draft    utter.Draft
}

func NewInputLine(
	screen *Screen,
	composer fake.Composer,
) *InputLine {
	return &InputLine{screen: screen, composer: composer}
}

func (l *InputLine) Leave(
	draft utter.Draft,
) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.draft = draft
	l.paint()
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
	PaintComposer(l.screen, l.composer.Ghost, draft)
}

func folded(
	text string,
) string {
	if strings.Contains(text, "\n") || uniseg.StringWidth(text) > widestShown {
		return foldedPaste
	}
	return text
}
