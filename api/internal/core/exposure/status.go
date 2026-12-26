package exposure

type Status struct {
	Enabled     bool
	Address     string
	Bound       string
	Reachable   []string
	Fingerprint string
	Error       string
}
