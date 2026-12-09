package provision

type attempt struct {
	space    string
	repo     string
	branch   string
	spec     Spec
	parent   Parent
	state    RetryState
	strategy strategy
}
