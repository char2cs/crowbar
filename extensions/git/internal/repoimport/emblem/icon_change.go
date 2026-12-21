package emblem

const SourceForge = "forge"

type IconChange struct {
	Icon   *string
	Image  []byte
	Source string
}

func (c IconChange) Chosen() (count int) {
	if c.Icon != nil {
		count++
	}
	if len(c.Image) > 0 {
		count++
	}
	if c.Source != "" {
		count++
	}
	return count
}
