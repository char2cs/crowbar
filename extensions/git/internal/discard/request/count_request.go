package request

type CountRequest struct {
	Space      string
	Key        string
	DropBranch bool
}
