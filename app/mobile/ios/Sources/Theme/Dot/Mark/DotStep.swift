import CoreGraphics

enum DotStep: String, CaseIterable, Identifiable {
  case left = "Move left"
  case right = "Move right"
  case higher = "Move up"
  case lower = "Move down"

  private static let length = 0.05

  var id: Self { self }

  private var way: CGPoint {
    switch self {
    case .left: CGPoint(x: -Self.length, y: 0)
    case .right: CGPoint(x: Self.length, y: 0)
    case .higher: CGPoint(x: 0, y: -Self.length)
    case .lower: CGPoint(x: 0, y: Self.length)
    }
  }

  func place(from spot: Spot) -> Spot {
    let whole = DotGrid(size: CGSize(width: 1, height: 1))
    return whole.spot(CGPoint(x: spot.across + way.x, y: spot.down + way.y))
  }
}
