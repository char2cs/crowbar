import CoreGraphics

struct CardPull: Equatable {
  enum Rest: CGFloat {
    case closed = 0
    case raised = 1
  }

  private static let band: CGFloat = 0.08
  private static let fling: CGFloat = 320
  private static let opens: CGFloat = 0.3
  private static let closes: CGFloat = 0.7

  let start: Rest
  let caught: CGFloat
  let travel: CGFloat

  func progress(moved: CGFloat) -> CGFloat {
    guard travel > 0 else { return caught }
    let reached = caught - moved / travel
    if reached < 0 { return reached * Self.band }
    if reached > 1 { return 1 + (reached - 1) * Self.band }
    return reached
  }

  func caught(
    at progress: CGFloat,
    moved: CGFloat,
    travel next: CGFloat
  ) -> CardPull {
    guard next > 0 else { return self }
    var reached = progress
    if progress < 0 { reached = progress / Self.band }
    if progress > 1 { reached = 1 + (progress - 1) / Self.band }
    return CardPull(start: start, caught: reached + moved / next, travel: next)
  }

  func rest(
    speed: CGFloat,
    at progress: CGFloat
  ) -> Rest {
    if speed < -Self.fling { return .raised }
    if speed > Self.fling { return .closed }
    let least = start == .closed ? Self.opens : Self.closes
    return progress > least ? .raised : .closed
  }

  func push(
    speed: CGFloat,
    from progress: CGFloat,
    to rest: Rest
  ) -> CGFloat {
    let left = (rest.rawValue - progress) * travel
    return left == 0 ? 0 : -speed / left
  }
}
