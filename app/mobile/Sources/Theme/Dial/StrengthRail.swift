import CoreGraphics

struct StrengthRail {
  static let thumb: CGFloat = 14

  private static let half: CGFloat = 0.5

  let width: CGFloat

  private var reach: CGFloat { max(1, width - Self.thumb) }

  func offset(at share: Double) -> CGFloat { share * reach }

  func middle(at share: Double) -> CGFloat { offset(at: share) + Self.thumb * Self.half }

  func share(at place: CGFloat) -> Double {
    (place - Self.thumb * Self.half) / reach
  }
}
