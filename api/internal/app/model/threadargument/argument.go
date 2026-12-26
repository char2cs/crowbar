package threadargument

func RequireThread(
	id string,
) error {
	if id == "" {
		return ErrThreadRequired
	}
	return nil
}
