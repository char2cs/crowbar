package rig

type scriptedStorage struct {
	deleted []string
}

func (s *scriptedStorage) List(string) (
	keys []string,
	err error,
) {
	return nil, nil
}

func (s *scriptedStorage) Delete(key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}
