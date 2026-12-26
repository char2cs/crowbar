package registry

type Registry interface {
	ForFile(
		path string,
	) (
		spec ServerSpec,
		ok bool,
	)
}

func New(
	overrides map[string]ServerSpec,
) Registry {
	index := defaultIndex()
	index.applyOverrides(overrides)
	return index
}
