package space

const (
	surfaceKey  = "surface"
	surfaceChat = "chat"
)

func ThreadBody(
	id string,
	folder string,
	prompt string,
) (
	body map[string]string,
) {
	body = map[string]string{IdKey: id, surfaceKey: surfaceChat}
	if folder != "" {
		body[folderKey] = folder
	}
	if prompt != "" {
		body[promptKey] = prompt
	}
	return body
}

const (
	ThreadsPathFormat = "/v1/spaces/%s/threads"
	folderKey         = "folder"
	promptKey         = "prompt"
)
