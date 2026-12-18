package connectref

type ConnectFields struct {
	URL        string
	Protocols  string
	Headers    map[string]string
	Credential string
	Schemes    []string
}
