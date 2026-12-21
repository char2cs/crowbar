package space

type Set interface {
	Add(
		id string,
	)

	Remove(
		id string,
	)

	List() (
		ids []string,
	)
}
