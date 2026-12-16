package lifecycle

func (p *ApiserveProcess) Exited() <-chan struct{} {
	return p.exited
}
