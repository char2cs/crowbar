package migrate

type Marks map[string]Counts

func (m Marks) Done(
	key string,
) bool {
	_, ok := m[key]
	return ok
}
