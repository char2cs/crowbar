import UIKit

struct Slide: Encodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case travelled, speed, phase
    case place = "at"
  }

  let place: Spot
  let travelled: Spot
  let speed: Spot
  let phase: Phase

  @MainActor
  init?(
    _ pan: UIPanGestureRecognizer,
    after covered: CGPoint,
    in host: UIView
  ) {
    guard let phase = Phase(pan.state) else { return nil }
    place = Spot(pan.location(in: host))
    let moved = pan.translation(in: host)
    travelled = Spot(CGPoint(x: covered.x + moved.x, y: covered.y + moved.y))
    speed = Spot(pan.velocity(in: host))
    self.phase = phase
  }
}
