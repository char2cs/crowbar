package protocol

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
