package mapwalk

type mappingSelector func(next any, sibling map[string]any) (any, bool)
