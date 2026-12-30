struct MenuGroup: Decodable, Equatable {
  let title: String?
  let entries: [MenuEntry]
}
