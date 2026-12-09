package discovery

import "strings"

const (
	frontFieldName        = "name"
	frontFieldDescription = "description"
)

type slashCommandMeta struct {
	name        string
	description string
}

func (m *slashCommandMeta) frontField(line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = strings.Trim(strings.TrimSpace(value), `"'`)
	switch strings.TrimSpace(key) {
	case frontFieldName:
		m.name = value
	case frontFieldDescription:
		m.description = value
	}
}
