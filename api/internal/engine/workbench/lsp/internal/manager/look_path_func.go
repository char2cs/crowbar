package manager

type lookPathFunc func(
	command string,
) (string, error)
