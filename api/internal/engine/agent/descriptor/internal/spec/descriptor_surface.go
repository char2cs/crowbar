package spec

func (d *Descriptor) SurfaceStartHere(name string) bool {
	surface, ok := d.Surfaces[name]
	return ok && surface.StartHere
}

func (d *Descriptor) SurfaceChannel(name string) Channel {
	return d.Surfaces[name].Channel
}
