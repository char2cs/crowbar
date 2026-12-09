package discard

func (s *Service) Label(
	space string,
	key string,
) (
	label string,
	err error,
) {
	all, err := s.listAll(space)
	if err != nil {
		return "", err
	}
	folder, err := find(all, key)
	if err != nil {
		return "", err
	}
	return folder.Label, nil
}
