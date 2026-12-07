package migration

type chatledgerReader struct {
	chats map[string]*ChatledgerLegacyChat
}
