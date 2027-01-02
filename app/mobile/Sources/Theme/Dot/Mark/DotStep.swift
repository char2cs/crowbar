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

  private static func held(_ share: CGFloat) -> CGFloat {
    min(1, max(0, share))
  }

  func place(from spot: Spot) -> Spot {
    Spot(CGPoint(x: Self.held(spot.across + way.x), y: Self.held(spot.down + way.y)))
  }
}
