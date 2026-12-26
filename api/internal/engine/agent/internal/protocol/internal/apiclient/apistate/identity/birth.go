package identity

type Birth interface {
	RecordBirth(values map[string]string)
	Reopen(values map[string]string) map[string]string
}
