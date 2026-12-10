package agent

type promptHomes struct {
	home string
}

func (p promptHomes) Home() (
	string,
	error,
) {
	return p.home, nil
}
