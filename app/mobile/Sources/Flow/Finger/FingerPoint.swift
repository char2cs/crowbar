struct FingerPoint: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case rests
    case across = "x"
    case down = "y"
  }

  let across: Double
  let down: Double
  var rests: Double?
}
