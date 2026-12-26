package safego

func Go(
	name string,
	fn func(),
) {
	go func() {
		defer Recover(name)
		fn()
	}()
}
