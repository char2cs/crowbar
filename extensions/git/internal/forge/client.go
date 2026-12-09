package forge

type client struct {
	repo  repoReader
	pulls pullReader
}

func newClient(
	cli *cliRunner,
	found detection,
) (
	c client,
	ok bool,
) {
	switch found.Kind {
	case KindGitHub:
		reader := newGitHub(cli, found.Remote)
		return client{repo: reader, pulls: reader}, true
	case KindGitLab:
		reader := newGitLab(cli)
		return client{repo: reader, pulls: reader}, true
	default:
		return client{}, false
	}
}
