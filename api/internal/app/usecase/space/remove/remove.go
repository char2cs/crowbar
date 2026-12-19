package remove

func New(
	deleter Deleter,
) Remover {
	return &removeService{deleter: deleter}
}
