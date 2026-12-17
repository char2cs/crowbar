package svgicon

type Validator struct {
	rules *rules
}

func NewValidator() *Validator {
	return &Validator{rules: buildRules()}
}
