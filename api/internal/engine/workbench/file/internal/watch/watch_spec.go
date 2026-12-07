package watch

type watchSpec struct {
	tree    string
	file    bool
	skip    func(dir string) bool
	anchors []string
}
