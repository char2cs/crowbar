package flow

type Declaration struct {
	ID           string `yaml:"id"`
	Question     string `yaml:"question"`
	Badge        *Badge `yaml:"badge"`
	Instructions string `yaml:"instructions"`
	Submit       string `yaml:"submit"`
}
