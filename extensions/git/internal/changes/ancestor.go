package change

type ancestor struct {
	folder Folder
	found  bool
}

func (a ancestor) branch() *string {
	if !a.found {
		return nil
	}
	return &a.folder.Branch
}

func (a ancestor) base() string {
	if !a.found {
		return ""
	}
	return a.folder.Branch
}
