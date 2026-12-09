package repoimport

const SourceForge = "forge"

type IconChange struct {
	Icon   *string
	Image  []byte
	Source string
}

func (c IconChange) chosen() (count int) {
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
