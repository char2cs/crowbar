struct MenuEntry: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let detail: String?
  let icon: Symbol?
  let role: PartRole
  let enabled: Bool
  let groups: [MenuGroup]?
}
