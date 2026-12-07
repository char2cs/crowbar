package mapping

type mappingSelector func(next any, sibling map[string]any) (any, bool)
