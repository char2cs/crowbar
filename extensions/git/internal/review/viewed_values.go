package review

type viewedValues struct {
	target
	Mark  []ViewedMark `json:"mark"`
	Clear []string     `json:"clear"`
}
