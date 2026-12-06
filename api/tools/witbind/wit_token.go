package witbind

type witToken struct {
	Kind    witTokenKind
	Text    string
	Escaped bool
	Line    int
}
