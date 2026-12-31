struct Area: Codable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case width, height
    case left = "x"
    case top = "y"
  }

  private static let half = 0.5

  let left: Double
  let top: Double
  let width: Double
  let height: Double

  var middle: (across: Double, down: Double) {
    (left + width * Self.half, top + height * Self.half)
  }

  func shows(_ other: Area) -> Bool {
    let isDrawn = other.width > 0 && other.height > 0
    let isBeside = other.left < left + width && other.left + other.width > left
    let isLevel = other.top < top + height && other.top + other.height > top
    return isDrawn && isBeside && isLevel
  }
}
