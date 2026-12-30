struct Choice: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let detail: String?
  let icon: Symbol?
}
