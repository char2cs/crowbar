package stream

type Spec struct {
	Tree    string
	File    bool
	Skip    func(dir string) bool
	Anchors []string
}
