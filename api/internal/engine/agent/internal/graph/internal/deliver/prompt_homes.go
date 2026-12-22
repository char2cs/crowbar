package deliver

type promptHomes struct {
	home string
}

func NewPromptHomes(
	home string,
) interface {
	Home() (string, error)
} {
	return promptHomes{home: home}
}

func (p promptHomes) Home() (
	string,
	error,
) {
	return p.home, nil
}
