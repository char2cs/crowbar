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
    in host: UIView
  ) {
    guard let phase = Phase(pan.state) else { return nil }
    place = Spot(pan.location(in: host))
    travelled = Spot(pan.translation(in: host))
    speed = Spot(pan.velocity(in: host))
    self.phase = phase
  }
}
