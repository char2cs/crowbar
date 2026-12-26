package catalog

func shellFiles() (
	files []string,
) {
	return []string{
		"shell/settings.json",
		"shell/layout.json",
		"shell/review-viewed.json",
		"shell/sidebar.json",
	}
}

func threadFiles() (
	files []string,
) {
	return []string{
		"chats/*/relay",
		"chats/*/prompt-requests",
		"projects/*/*/workspaces/*/storages",
		"projects/*/workspaces/*/storages",
	}
}
