struct PlacesContent: Decodable, Equatable {
  let title: String
  let places: [Choice]
  let chosen: String?
}
