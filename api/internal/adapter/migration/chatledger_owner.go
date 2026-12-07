package migration

type ChatledgerOwner func(provider, sessionID string) (chatID string, ok bool)
