package span

type Location struct {
	FilePath string `json:"filePath"`
	Range    Range  `json:"range"`
}
