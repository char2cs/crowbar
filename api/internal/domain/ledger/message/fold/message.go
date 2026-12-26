package fold

import (
	"cmp"
	"sort"
	"strings"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
)

type message struct {
	ledgermessage.Content
	reply     string
	chunks    map[int]chunk
	completes []string
	forced    bool
	late      bool
}

func (m *message) take(body ledgermessage.AssistantText) {
	if body.Index == ledgermessage.IndexComplete {
		m.completes = append(m.completes, body.Text)
		m.Phase = cmp.Or(body.Phase, m.Phase)
		return
	}
	if _, dup := m.chunks[body.Index]; !dup {
		m.chunks[body.Index] = chunk{text: body.Text, final: body.Final}
	}
}

func (m *message) text() (
	string,
	bool,
) {
	stream, final := m.stream()
	text := ""
	if final {
		text = stream
	}
	for _, c := range m.completes {
		text = fuller(text, c)
	}
	if final {
		return text, true
	}
	if text == "" {
		return m.present(), len(m.completes) > 0
	}
	return fuller(text, stream), true
}

func (m *message) stream() (
	string,
	bool,
) {
	var b strings.Builder
	for i := 0; ; i++ {
		c, ok := m.chunks[i]
		if !ok {
			return b.String(), false
		}
		b.WriteString(c.text)
		if c.final {
			return b.String(), true
		}
	}
}

func (m *message) present() string {
	indexes := make([]int, 0, len(m.chunks))
	for i := range m.chunks {
		indexes = append(indexes, i)
	}
	sort.Ints(indexes)
	var b strings.Builder
	for _, i := range indexes {
		b.WriteString(m.chunks[i].text)
	}
	return b.String()
}
