import Foundation

struct UnitTurn {
  enum Arc { case small, large }
  enum Way { case back, forth }

  private static let half = 0.5

  let middle: CGPoint
  let start: Double
  let sweep: Double

  init(
    from start: CGPoint,
    to end: CGPoint,
    arc: Arc,
    way: Way
  ) {
    let across = CGPoint(x: end.x - start.x, y: end.y - start.y)
    let length = hypot(across.x, across.y)
    let away = max(0, 1 / (length * length) - Self.half * Self.half).squareRoot()
    let side = (arc == .large) == (way == .forth) ? -away : away
    let middle = CGPoint(
      x: (start.x + end.x) * Self.half - side * across.y,
      y: (start.y + end.y) * Self.half + side * across.x
    )
    self.middle = middle
    self.start = atan2(start.y - middle.y, start.x - middle.x)
    let turn = atan2(end.y - middle.y, end.x - middle.x) - self.start
    sweep = Self.sweep(turn, way)
  }

  func point(
    at angle: Double,
    pulled pull: Double
  ) -> CGPoint {
    CGPoint(
      x: middle.x + cos(angle) - pull * sin(angle),
      y: middle.y + sin(angle) + pull * cos(angle)
    )
  }

  private static func sweep(
    _ turn: Double,
    _ way: Way
  ) -> Double {
    let whole = Double.pi / half
    switch way {
    case .forth: return turn < 0 ? turn + whole : turn
    case .back: return turn > 0 ? turn - whole : turn
    }
  }
}
