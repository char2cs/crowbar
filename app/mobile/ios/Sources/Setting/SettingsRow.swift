struct SettingsRow: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let detail: String?
  let icon: Symbol?
  let tone: Tone
  let controls: [SettingsControl]
  let menu: [MenuGroup]

  var isWide: Bool { controls.contains(where: \.isWide) }

  var opens: String? { controls.lazy.compactMap(\.opens).first }
}
