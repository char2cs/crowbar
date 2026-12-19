package output

type Owner func(provider, sessionID string) (chatID string, ok bool)
