package capture

import "strings"

const (
	frontFieldName        = "name"
	frontFieldDescription = "description"
)

type SlashCommandMeta struct {
	Name        string
	Description string
}

func (m *SlashCommandMeta) FrontField(line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = strings.Trim(strings.TrimSpace(value), `"'`)
	switch strings.TrimSpace(key) {
	case frontFieldName:
		m.Name = value
	case frontFieldDescription:
		m.Description = value
	}
}
