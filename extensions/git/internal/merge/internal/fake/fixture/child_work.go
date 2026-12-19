package fixture

func ChildWork(f Fixture) {
	f.Commit(f.Child(), "b.txt", "b\n")
}
