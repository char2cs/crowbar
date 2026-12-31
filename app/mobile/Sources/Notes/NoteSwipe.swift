import CoreGraphics

struct NoteSwipe {
  private static let far: CGFloat = 60
  private static let fast: CGFloat = 500

  let travelled: CGPoint
  let speed: CGPoint

  private var isSideways: Bool { abs(travelled.x) > travelled.y }

  var way: CGPoint {
    isSideways ? CGPoint(x: travelled.x, y: 0) : CGPoint(x: 0, y: travelled.y)
  }

  var takesAway: Bool {
    let along = isSideways ? travelled.x : travelled.y
    let pace = isSideways ? speed.x : speed.y
    let goesOn = along * pace > 0 && abs(pace) > Self.fast
    let isHeld = along * pace < 0 && abs(pace) > Self.fast
    return goesOn || (abs(along) > Self.far && !isHeld)
  }

  func exit(past size: CGSize) -> CGPoint {
    guard isSideways else { return CGPoint(x: 0, y: size.height) }
    return CGPoint(x: travelled.x < 0 ? -size.width : size.width, y: 0)
  }
}
