struct PlacesContent: Decodable, Equatable {
  struct Note: Decodable, Equatable {
    let text: String
    let busy: Bool
    let retry: String?
  }

  let title: String
  let places: [Choice]
  let chosen: String?
  let note: Note?
}
