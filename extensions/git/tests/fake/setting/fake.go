package setting

type Fake struct {
	values map[string]string
}

func NewSettings() *Fake {
	return &Fake{values: map[string]string{}}
}

func (s *Fake) Put(
	key string,
	value string,
) {
	s.values[key] = value
}

func (s *Fake) Get(key string) (
	value string,
	found bool,
) {
	value, found = s.values[key]
	return value, found
}
