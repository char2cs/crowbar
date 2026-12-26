package adapter

const dbExtension = ".db"

type Owner int

const (
	Space Owner = iota
	Folder
	Client
	Setting
	Operation
	Agents
	Terminal
	Extension
	Bus
	ownerCount
)

func (o Owner) name() string {
	switch o {
	case Space:
		return "space"
	case Folder:
		return "folder"
	case Client:
		return "client"
	case Setting:
		return "setting"
	case Operation:
		return "operation"
	case Agents:
		return "agents"
	case Terminal:
		return "terminal"
	case Extension:
		return "extension"
	case Bus:
		return "bus"
	case ownerCount:
		return ""
	default:
		return ""
	}
}

func (o Owner) file() string {
	return o.name() + dbExtension
}

func (o Owner) eventSourced() bool {
	return o == Folder || o == Agents
}
