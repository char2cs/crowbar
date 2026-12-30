package work

type Program struct {
	Name    string
	Args    []string
	Dir     string
	Roots   []string
	Env     []string
	Stdin   []byte
	Secrets []Secret
}
