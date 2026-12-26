package lsp

type ServerState string

const (
	ServerUnsupported  ServerState = "unsupported"
	ServerNotInstalled ServerState = "notInstalled"
	ServerStopped      ServerState = "stopped"
	ServerRunning      ServerState = "running"
)
