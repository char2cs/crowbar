package setting

type Settings struct {
	values map[string]string
}

func NewSettings() *Settings {
	return &Settings{values: map[string]string{}}
}

func (s *Settings) Put(
	key string,
	value string,
) {
	s.values[key] = value
}

func (s *Settings) Get(key string) (
	value string,
	found bool,
) {
	value, found = s.values[key]
	return value, found
}
