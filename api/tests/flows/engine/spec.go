package engine

type Spec struct {
	Binary   Binary
	Home     Home
	Env      map[string]string
	Version  APIVersion
	Timeouts Timeouts
}
