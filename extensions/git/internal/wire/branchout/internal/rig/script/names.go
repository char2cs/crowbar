package script

type Names struct{ Name string }

func (n Names) Short() string {
	return n.Name
}
