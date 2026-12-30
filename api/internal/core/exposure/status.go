package exposure

type Status struct {
	Enabled     bool
	Address     string
	Bound       string
	Reachable   []string
	Fingerprint string
	Digest      string
	Error       string
}
