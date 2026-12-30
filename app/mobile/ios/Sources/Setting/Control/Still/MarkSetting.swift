struct MarkSetting: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case label
    case isOn = "on"
  }

  let label: String
  let isOn: Bool
}
