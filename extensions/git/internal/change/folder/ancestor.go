package folder

type Ancestor struct {
	Folder Folder
	Found  bool
}

func (a Ancestor) Branch() *string {
	if !a.Found {
		return nil
	}
	return &a.Folder.Branch
}

func (a Ancestor) Base() string {
	if !a.Found {
		return ""
	}
	return a.Folder.Branch
}
