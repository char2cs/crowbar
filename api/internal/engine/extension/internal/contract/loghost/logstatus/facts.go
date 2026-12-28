package logstatus

import (
	"slices"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
)

type Facts struct {
	Title string
	Rows  []Fact
}

func (f Facts) Named() (
	named notice.Facts,
) {
	named.Title = f.Title
	for _, row := range f.Rows {
		named.Rows = append(named.Rows, notice.Fact{Label: row.Label, Value: row.Value, Tone: toneName(row.Tone), Note: row.Note})
	}
	return named
}

func (f Facts) equal(
	other Facts,
) bool {
	return f.Title == other.Title && slices.Equal(f.Rows, other.Rows)
}

func (f Facts) clone() Facts {
	return Facts{Title: f.Title, Rows: slices.Clone(f.Rows)}
}

func Bounded(
	title string,
	rows []witlog.Fact,
) (
	facts Facts,
) {
	if len(rows) == 0 {
		return facts
	}
	facts.Title = cut(title, quota.MaxFactNameBytes)
	for _, row := range rows[:min(len(rows), quota.MaxFactRows)] {
		note := ""
		if row.Note != nil {
			note = cut(*row.Note, quota.MaxFactTextBytes)
		}
		facts.Rows = append(facts.Rows, Fact{
			Label: cut(row.Label, quota.MaxFactNameBytes),
			Value: cut(row.Value, quota.MaxFactTextBytes),
			Tone:  row.Tone,
			Note:  note,
		})
	}
	return facts
}

func cut(
	text string,
	limit int,
) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}
