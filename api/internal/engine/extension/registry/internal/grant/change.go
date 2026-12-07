package grant

type Change struct {
	Grants    []Capability
	Templates []string
	Tools     []string
}

func (c Change) Empty() bool {
	return len(c.Grants) == 0 && len(c.Templates) == 0 && len(c.Tools) == 0
}
