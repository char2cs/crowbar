package migrate

type Progress struct {
	Phase Phase
	Step  ID
	Index int
	Total int
}
