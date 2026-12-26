package launch

type LookPath func(
	command string,
) (string, error)
