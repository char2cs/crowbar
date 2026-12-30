import UIKit

struct Slide: Encodable, Equatable {
  enum Side: String, Encodable {
    case edge, page
  }

  private enum CodingKeys: String, CodingKey {
    case side, travelled, speed, phase
    case place = "at"
  }

  private static let edge: CGFloat = 30

  let side: Side
  let place: Spot
  let travelled: Spot
  let speed: Spot
  let phase: Phase

  @MainActor
  init?(
    _ pan: UIPanGestureRecognizer,
    in host: UIView
  ) {
    guard let phase = Phase(pan.state) else { return nil }
    let now = pan.location(in: host)
    let moved = pan.translation(in: host)
    side = now.x - moved.x < Self.edge ? .edge : .page
    place = Spot(now)
    travelled = Spot(moved)
    speed = Spot(pan.velocity(in: host))
    self.phase = phase
  }
}
