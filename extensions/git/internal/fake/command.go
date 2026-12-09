package fake

type Command struct {
	Template  string
	Args      []string
	Cwd       string
	Env       []Pair
	Stdin     []byte
	TimeoutMs *uint32
}
