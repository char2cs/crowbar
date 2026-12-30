struct ActionButton: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let role: PartRole
  let enabled: Bool
}
