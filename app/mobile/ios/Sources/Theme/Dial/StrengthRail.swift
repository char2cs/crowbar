import CoreGraphics

struct StrengthRail {
  private static let half: CGFloat = 0.5

  let width: CGFloat

  private var reach: CGFloat { max(1, width - StrengthThumb.width) }

  func offset(at share: Double) -> CGFloat { share * reach }

  func share(at place: CGFloat) -> Double {
    (place - StrengthThumb.width * Self.half) / reach
  }
}
