package move

type ReparentRequest struct {
	Dir    string
	NewTip string
	Base   string
	Branch string
}
