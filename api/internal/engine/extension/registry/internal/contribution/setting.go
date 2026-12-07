package contribution

type Setting struct {
	Key         string
	Section     string
	Title       string
	Description string
	Type        string
	Default     any
	Scope       string
}
