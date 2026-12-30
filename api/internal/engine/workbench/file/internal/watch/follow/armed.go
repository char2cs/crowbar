package follow

type armed struct {
	tree  Tree
	chain chain
	moved chan struct{}
}
