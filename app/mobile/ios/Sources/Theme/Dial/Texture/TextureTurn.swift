import CoreGraphics

struct TextureTurn {
  private static let travel: CGFloat = 6
  private static let slack: CGFloat = 4

  let start: ThemeAmount

  func value(after translation: CGSize) -> Double {
    start.value(steps: Double((-translation.height / Self.travel).rounded()))
  }

  static func isTap(_ translation: CGSize) -> Bool {
    abs(translation.height) < slack && abs(translation.width) < slack
  }
}
