package watch

type ProcFactory func(
	spec Spec,
) (Proc, error)

func NewTreeProcs(
	dispatcher Dispatcher,
	matchers Matchers,
) ProcFactory {
	return func(
		spec Spec,
	) (
		Proc,
		error,
	) {
		if !spec.Owner {
			skip := matchers.Viewer(spec.Root, spec.IgnorePatterns)
			return NewViewerTree(spec.Key, spec.Root, skip, dispatcher), nil
		}
		skip := matchers.Owner(spec.Root, spec.IgnorePatterns)
		w, err := NewOwnerTree(spec.Key, spec.Root, spec.IgnoreGlobs, skip, dispatcher)
		if err != nil {
			return nil, err
		}
		return w, nil
	}
}
