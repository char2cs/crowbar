package client

import "slices"

func (c Client) Outdated(
	all []Client,
) (
	outdated []Client,
) {
	earlier := c.earlier(all)
	for _, other := range all {
		sameDevice := slices.Contains(earlier, other.ID) || slices.Contains(earlier, other.Replaces)
		stillPaired := other.ID != c.ID && other.RevokedAt == nil
		if sameDevice && stillPaired {
			outdated = append(outdated, other)
		}
	}
	return outdated
}

func (c Client) earlier(
	all []Client,
) (
	ids []string,
) {
	for id := c.Replaces; id != ""; id = replacedBy(id, all) {
		ids = append(ids, id)
	}
	return ids
}

func replacedBy(
	id string,
	all []Client,
) string {
	at := slices.IndexFunc(all, func(client Client) bool { return client.ID == id })
	if at < 0 {
		return ""
	}
	return all[at].Replaces
}
