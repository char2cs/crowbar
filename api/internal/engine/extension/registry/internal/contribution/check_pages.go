package contribution

const (
	whenAny             = "any"
	forThread           = "thread"
	forFolder           = "folder"
	reasonOneThreadView = "at most one view may be for: thread"
)

func checkPages(set Set) error {
	if err := checkTabs(set.IDETabs); err != nil {
		return err
	}
	if err := checkViews(set.Views); err != nil {
		return err
	}
	return checkSidebars(set.Sidebars)
}

func checkTabs(tabs []IDETab) error {
	key := member(keyContrib, "ide-tabs")
	ids := make([]string, 0, len(tabs))
	for index, tab := range tabs {
		at := element(key, index)
		err := requireFields(
			field{key: member(at, "id"), value: tab.ID},
			field{key: member(at, "title"), value: tab.Title},
			field{key: member(at, "icon"), value: tab.Icon},
			field{key: member(at, "entry"), value: tab.Entry},
		)
		if err != nil {
			return err
		}
		if err = requireOneOf(member(at, "when"), tab.When, forThread, forFolder, whenAny); err != nil {
			return err
		}
		ids = append(ids, tab.ID)
	}
	return rejectDuplicate(key, ids)
}

func checkViews(views []View) error {
	key := member(keyContrib, "views")
	threadViews := 0
	ids := make([]string, 0, len(views))
	for index, view := range views {
		at := element(key, index)
		err := requireFields(
			field{key: member(at, "id"), value: view.ID},
			field{key: member(at, "entry"), value: view.Entry},
		)
		if err != nil {
			return err
		}
		if err = requireOneOf(member(at, "for"), view.For, forFolder, forThread); err != nil {
			return err
		}
		ids = append(ids, view.ID)
		if view.For == forThread {
			threadViews++
		}
	}
	if threadViews > 1 {
		return reject(key, reasonOneThreadView)
	}
	return rejectDuplicate(key, ids)
}

func checkSidebars(sidebars []Sidebar) error {
	key := member(keyContrib, "sidebars")
	ids := make([]string, 0, len(sidebars))
	for index, sidebar := range sidebars {
		at := element(key, index)
		err := requireFields(
			field{key: member(at, "id"), value: sidebar.ID},
			field{key: member(at, "title"), value: sidebar.Title},
			field{key: member(at, "icon"), value: sidebar.Icon},
			field{key: member(at, "entry"), value: sidebar.Entry},
		)
		if err != nil {
			return err
		}
		ids = append(ids, sidebar.ID)
	}
	return rejectDuplicate(key, ids)
}
