package shell

type State struct {
	Screen string       `json:"screen"`
	Spaces []SpaceEntry `json:"spaces"`
	Tree   []TreeEntry  `json:"tree"`
	Tabs   []TabEntry   `json:"tabs"`
	Theme  string       `json:"theme"`
	Modal  *ModalEntry  `json:"modal"`
}
