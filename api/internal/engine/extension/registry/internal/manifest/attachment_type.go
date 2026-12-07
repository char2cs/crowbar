package manifest

type AttachmentType struct {
	ID    string   `yaml:"id"`
	Title string   `yaml:"title"`
	Icon  string   `yaml:"icon"`
	Mime  []string `yaml:"mime"`
	Open  string   `yaml:"open"`
}
