package redact

type Masker interface {
	Redact(args []string) (safe []string)
}
