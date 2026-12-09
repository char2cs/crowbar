package review

import "slices"

func (s *Service) withAvatars(threads []Thread) []Thread {
	avatars := s.fetchAvatars(authorsOf(threads))
	for i := range threads {
		attachAvatars(threads[i].Messages, avatars)
	}
	return threads
}

func (s *Service) fetchAvatars(logins []string) (fetched map[string]string) {
	fetched = make(map[string]string, len(logins))
	for _, login := range logins {
		fetched[login] = s.avatarOrNone(login)
	}
	return fetched
}

func (s *Service) avatarOrNone(login string) string {
	dataURL, err := s.avatars.DataURL(login)
	if err != nil {
		return ""
	}
	return dataURL
}

func authorsOf(threads []Thread) []string {
	var logins []string
	for _, thread := range threads {
		logins = append(logins, peopleIn(thread.Messages)...)
	}
	slices.Sort(logins)
	return slices.Compact(logins)
}

func peopleIn(messages []Message) (logins []string) {
	for _, message := range messages {
		if isPerson(message) {
			logins = append(logins, message.Author)
		}
	}
	return logins
}

func attachAvatars(
	messages []Message,
	avatars map[string]string,
) {
	for i := range messages {
		if isPerson(messages[i]) {
			messages[i].AvatarURL = avatars[messages[i].Author]
		}
	}
}

func isPerson(message Message) bool {
	return !message.IsAgent && message.Author != ""
}
