struct SettingsRow: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let detail: String?
  let icon: Symbol?
  let tone: Tone
  let controls: [SettingsControl]
  let menu: [MenuGroup]

  var isWide: Bool { controls.contains(where: \.isWide) }

  var whole: String? { isSplit ? nil : opens }

  var label: String? { isSplit ? opens : nil }

  var isSplit: Bool { opens != nil && !controls.allSatisfy(\.isStill) }

  private var opens: String? { controls.lazy.compactMap(\.opens).first }
}
