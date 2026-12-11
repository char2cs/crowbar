package thread

func requireThread(
	id string,
) error {
	if id == "" {
		return ErrThreadRequired
	}
	return nil
}
