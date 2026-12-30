struct ThemeDot: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case color
    case place = "at"
  }

  let place: Spot
  let color: Tint
}
