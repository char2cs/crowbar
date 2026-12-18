package script

type Storage struct {
	Deleted []string
}

func (s *Storage) List(string) (
	keys []string,
	err error,
) {
	return nil, nil
}

func (s *Storage) Delete(key string) error {
	s.Deleted = append(s.Deleted, key)
	return nil
}
