package spec

type ChannelBlock struct {
	In               WireRef                      `yaml:"in"`
	Ask              WireRef                      `yaml:"ask"`
	When             WhenMap                      `yaml:"when"`
	Map              FieldMap                     `yaml:"map"`
	Fixtures         []string                     `yaml:"fixtures"`
	Unverified       bool                         `yaml:"unverified"`
	UnverifiedFields []string                     `yaml:"unverified_fields"`
	ByWire           map[string]map[string]string `yaml:"by_wire"`
}

func (b *ChannelBlock) wireEvent() (
	WireRef,
	string,
) {
	if !b.Ask.Empty() {
		return b.Ask, directionAsk
	}
	if !b.In.Empty() {
		return b.In, directionIn
	}
	return nil, ""
}
