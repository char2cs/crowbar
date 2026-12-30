import Foundation

struct Spot: Encodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case across = "x"
    case down = "y"
  }

  let across: Double
  let down: Double

  init(_ point: CGPoint) {
    across = point.x
    down = point.y
  }
}
