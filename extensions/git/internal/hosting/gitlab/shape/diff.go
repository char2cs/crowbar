package shape

type Diff struct {
	NewPath     string `json:"new_path"`
	OldPath     string `json:"old_path"`
	Diff        string `json:"diff"`
	NewFile     bool   `json:"new_file"`
	DeletedFile bool   `json:"deleted_file"`
	RenamedFile bool   `json:"renamed_file"`
}
