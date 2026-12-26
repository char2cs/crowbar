package registry

type ServerSpec struct {
	Command               string
	Args                  []string
	LanguageID            string
	Extensions            []string
	InitializationOptions map[string]any
}
