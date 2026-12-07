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
		skip := matchers.Skip(spec.Root, spec.IgnorePatterns)
		w, err := NewTree(spec.Key, spec.Root, spec.IgnoreGlobs, skip, dispatcher)
		if err != nil {
			return nil, err
		}
		return w, nil
	}
}
