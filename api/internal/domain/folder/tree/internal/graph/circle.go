package graph

func (g Graph) cutCircles() {
	for circling := g.circling(); len(circling) > 0; circling = g.circling() {
		for _, id := range circling {
			delete(g.above, id)
		}
	}
}

func (g Graph) circling() (
	rows []string,
) {
	walkedFrom := make(map[string]string, len(g.folders))
	for _, home := range g.homes {
		met := g.climb(home, walkedFrom)
		if met != "" && walkedFrom[met] == home {
			rows = append(rows, g.hungHomes(met)...)
		}
	}
	return rows
}

func (g Graph) climb(
	from string,
	walkedFrom map[string]string,
) (
	met string,
) {
	for met = from; met != "" && walkedFrom[met] == ""; met = g.Parent(met) {
		walkedFrom[met] = from
	}
	return met
}

func (g Graph) hungHomes(
	onCircle string,
) (
	homes []string,
) {
	for _, id := range append(g.Above(onCircle), onCircle) {
		_, isFolder := g.folders[id]
		if isFolder && g.above[id] != "" {
			homes = append(homes, id)
		}
	}
	return homes
}
