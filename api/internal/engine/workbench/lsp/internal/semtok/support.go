package semtok

type Support struct {
	full   bool
	delta  bool
	rng    bool
	types  []uint32
	modMap []uint32
}

func (s Support) Full() bool { return s.full }

func (s Support) Delta() bool { return s.delta }

func (s Support) Range() bool { return s.rng }
