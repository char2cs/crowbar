package drift

type Refs interface {
	Tips(
		root string,
		refs []string,
	) (
		commits map[string]string,
		err error,
	)
}
