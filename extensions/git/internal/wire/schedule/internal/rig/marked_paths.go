package rig

type markedPaths struct {
	byFolder map[string][]string
}

func (m markedPaths) Badged(folder string) (
	paths []string,
	err error,
) {
	return m.byFolder[folder], nil
}

func (m markedPaths) Record(
	folder string,
	paths []string,
) error {
	m.byFolder[folder] = paths
	return nil
}
