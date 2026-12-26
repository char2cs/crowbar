package mapwalk

type selector func(next any, sibling map[string]any) (any, bool)
