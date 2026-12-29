package vtscreen

import (
	"strings"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

func (m *vtModel) ScreenText() string {
	cols, rows := m.emu.Width(), m.emu.Height()
	var out strings.Builder
	out.Grow(cols * rows)
	for y := range rows {
		if y > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(strings.TrimRight(m.rowText(y, cols), " "))
	}
	return out.String()
}

func (m *vtModel) rowText(
	y int,
	cols int,
) string {
	var line strings.Builder
	line.Grow(cols)
	for x := range cols {
		line.WriteString(m.cellText(x, y))
	}
	return line.String()
}

func (m *vtModel) cellText(
	x int,
	y int,
) string {
	cell := m.emu.CellAt(x, y)
	if cell == nil {
		return " "
	}
	return cell.String()
}

func (m *vtModel) ScreenState() terminal.ScreenState {
	pos := m.emu.CursorPosition()
	return terminal.ScreenState{
		Text:           m.ScreenText(),
		CursorRow:      pos.Y,
		CursorCol:      pos.X,
		Faint:          m.faintCells(),
		BracketedPaste: m.shadow.Modes[decmode.DecModeBracketedPaste],
	}
}

func (m *vtModel) Unfinished() bool {
	return m.shadow.Synchronized || m.scanner.Open()
}

func (m *vtModel) faintCells() (faint [][]bool) {
	rows := m.emu.Height()
	faint = make([][]bool, rows)
	for y := range rows {
		faint[y] = m.faintRow(y)
	}
	return faint
}

func (m *vtModel) faintRow(
	y int,
) (row []bool) {
	cols := m.emu.Width()
	row = make([]bool, cols)
	for x := range cols {
		row[x] = isFaint(m.emu.CellAt(x, y))
	}
	return row
}

func isFaint(
	cell *uv.Cell,
) bool {
	return cell != nil && cell.Style.Attrs&uv.AttrFaint != 0
}
