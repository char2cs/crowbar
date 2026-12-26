package termscreen

import "strings"

type termpromptAim struct {
	cursor string
	down   string
	up     string
	option string
	keys   string
}

func (a termpromptAim) keysFor(
	screen string,
) (
	keys string,
	aimed bool,
) {
	if a.option == "" {
		return a.keys, true
	}
	rows := strings.Split(screen, "\n")
	wanted := squeeze(a.option)
	cursor, hasCursor := onlyRow(rows, func(row string) bool {
		return strings.Contains(row, a.cursor)
	})
	option, hasOption := onlyRow(rows, func(row string) bool {
		squeezed := squeeze(row)
		return squeezed != "" && strings.Contains(squeezed, wanted)
	})
	if !hasCursor || !hasOption {
		return "", false
	}
	if option >= cursor {
		return strings.Repeat(a.down, option-cursor) + a.keys, true
	}
	return strings.Repeat(a.up, cursor-option) + a.keys, true
}

func onlyRow(
	rows []string,
	matches func(row string) bool,
) (
	index int,
	unique bool,
) {
	found := -1
	for position, row := range rows {
		if !matches(row) {
			continue
		}
		if found >= 0 {
			return 0, false
		}
		found = position
	}
	return found, found >= 0
}
