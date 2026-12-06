package binding

type Route struct {
	Method string            `yaml:"method"`
	Path   string            `yaml:"path"`
	Fields map[string]string `yaml:"fields"`
}

func (r Route) wireName(
	arg string,
) string {
	if renamed, found := r.Fields[arg]; found {
		return renamed
	}
	return arg
}
