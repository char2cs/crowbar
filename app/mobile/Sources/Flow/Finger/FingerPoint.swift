struct FingerPoint: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case lies, rests
    case across = "x"
    case down = "y"
  }

  let across: Double
  let down: Double
  var lies: Double?
  var rests: Double?
}
