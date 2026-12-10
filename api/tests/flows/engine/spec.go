package engine

type Spec struct {
	Binary   Binary
	Home     Home
	Env      map[string]string
	Version  APIVersion
	Timeouts Timeouts
	Host     string
	Fakes    string
}

func (s Spec) HostFlag() string {
	if s.Host == "" {
		return hostUnix
	}
	return s.Host
}
