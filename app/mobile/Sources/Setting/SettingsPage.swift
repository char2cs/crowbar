struct SettingsPage: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let detail: String?
  let sections: [SettingsSection]
  let buttons: [ActionButton]

  var hasGrips: Bool { sections.contains(where: \.hasGrips) }
}
