package manifest

const (
	whenAny             = "any"
	forThread           = "thread"
	forFolder           = "folder"
	reasonOneThreadView = "at most one view may be for: thread"
)

func validatePages(parsed Manifest) error {
	contributes := parsed.Contributes
	if err := validateTabs(parsed, contributes.IDETabs); err != nil {
		return err
	}
	if err := validateViews(parsed, contributes.Views); err != nil {
		return err
	}
	return validateSidebars(parsed, contributes.Sidebars)
}

func validateTabs(
	parsed Manifest,
	tabs []IDETab,
) error {
	key := member(keyContrib, "ide-tabs")
	for index, tab := range tabs {
		if err := validateTab(parsed, element(key, index), tab); err != nil {
			return err
		}
	}
	return rejectDuplicate(key, tabIDs(tabs))
}

func validateTab(
	parsed Manifest,
	key string,
	tab IDETab,
) error {
	err := requireFields(
		required{key: member(key, "id"), value: tab.ID},
		required{key: member(key, "title"), value: tab.Title},
		required{key: member(key, "icon"), value: tab.Icon},
	)
	if err != nil {
		return err
	}
	if err = requireOneOf(member(key, "when"), tab.When, forThread, forFolder, whenAny); err != nil {
		return err
	}
	return requireEntry(parsed, member(key, "entry"), tab.Entry)
}

func validateViews(
	parsed Manifest,
	views []View,
) error {
	key := member(keyContrib, "views")
	threadViews := 0
	ids := make([]string, 0, len(views))
	for index, view := range views {
		if err := validateView(parsed, element(key, index), view); err != nil {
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

func validateView(
	parsed Manifest,
	key string,
	view View,
) error {
	if err := requireFields(required{key: member(key, "id"), value: view.ID}); err != nil {
		return err
	}
	if err := requireOneOf(member(key, "for"), view.For, forFolder, forThread); err != nil {
		return err
	}
	return requireEntry(parsed, member(key, "entry"), view.Entry)
}

func validateSidebars(
	parsed Manifest,
	sidebars []Sidebar,
) error {
	key := member(keyContrib, "sidebars")
	for index, sidebar := range sidebars {
		if err := validateSidebar(parsed, element(key, index), sidebar); err != nil {
			return err
		}
	}
	return rejectDuplicate(key, sidebarIDs(sidebars))
}

func validateSidebar(
	parsed Manifest,
	key string,
	sidebar Sidebar,
) error {
	err := requireFields(
		required{key: member(key, "id"), value: sidebar.ID},
		required{key: member(key, "title"), value: sidebar.Title},
		required{key: member(key, "icon"), value: sidebar.Icon},
	)
	if err != nil {
		return err
	}
	return requireEntry(parsed, member(key, "entry"), sidebar.Entry)
}
