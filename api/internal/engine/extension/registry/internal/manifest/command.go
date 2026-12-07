package manifest

type Command struct {
	ID         string `yaml:"id"`
	Title      string `yaml:"title"`
	When       string `yaml:"when"`
	Keybinding string `yaml:"keybinding"`
	Opens      *Opens `yaml:"opens"`
}
