struct SettingsContent: Decodable, Equatable {
  let pages: [SettingsPage]

  func page(_ id: String) -> SettingsPage? { pages.first { $0.id == id } }

  func without(_ gone: Set<String>) -> Self {
    Self(pages: pages.filter { !gone.contains($0.id) })
  }

  func gone(from path: [String]) -> [String] {
    pages.dropFirst().map(\.id).filter { !path.contains($0) }.reversed()
  }
}
