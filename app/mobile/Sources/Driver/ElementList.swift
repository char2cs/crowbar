struct ElementList: Decodable, Equatable {
  let timesAtRest: Int
  let items: [ElementItem]
}
