package decorate

type FullError struct {
	Target Target
}

func (e FullError) Error() string {
	return "decorate: decorations full for " + string(e.Target.Kind) + " " + e.Target.ID
}
