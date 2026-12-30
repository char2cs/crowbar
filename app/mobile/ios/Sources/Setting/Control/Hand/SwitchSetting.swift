struct SwitchSetting: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case id, label, enabled
    case isOn = "on"
  }

  let id: String
  let label: String
  let isOn: Bool
  let enabled: Bool
}
