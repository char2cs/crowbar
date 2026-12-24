package place

type Index struct {
	lines []string
	at    map[string][]int
}

func NewIndex(text string) Index {
	lines := Lines(text)
	at := make(map[string][]int, len(lines))
	for i, line := range lines {
		at[line] = append(at[line], i)
	}
	return Index{lines: lines, at: at}
}

func (i Index) Lines() []string {
	return i.lines
}
