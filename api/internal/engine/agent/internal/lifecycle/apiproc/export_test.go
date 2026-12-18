package apiproc

func (p *ApiserveProcess) Exited() <-chan struct{} {
	return p.exited
}
