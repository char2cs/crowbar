package wire

type ChannelBlock struct {
	In               Ref                          `yaml:"in"`
	Ask              Ref                          `yaml:"ask"`
	When             WhenMap                      `yaml:"when"`
	Map              FieldMap                     `yaml:"map"`
	Fixtures         []string                     `yaml:"fixtures"`
	Unverified       bool                         `yaml:"unverified"`
	UnverifiedFields []string                     `yaml:"unverified_fields"`
	ByWire           map[string]map[string]string `yaml:"by_wire"`
	LeavesRunning    []string                     `yaml:"leaves_running"`
}

func (b *ChannelBlock) WireEvent() (
	Ref,
	string,
) {
	if !b.Ask.Empty() {
		return b.Ask, DirectionAsk
	}
	if !b.In.Empty() {
		return b.In, DirectionIn
	}
	return nil, ""
}
