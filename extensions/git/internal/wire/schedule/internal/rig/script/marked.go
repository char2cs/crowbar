package script

type Marked struct {
	ByFolder map[string][]string
}

func (m Marked) Badged(folder string) (
	paths []string,
	err error,
) {
	return m.ByFolder[folder], nil
}

func (m Marked) Record(
	folder string,
	paths []string,
) error {
	m.ByFolder[folder] = paths
	return nil
}
