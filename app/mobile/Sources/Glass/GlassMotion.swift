import UIKit

@MainActor
enum GlassMotion {
  private static let duration: TimeInterval = 0.45

  static func play(
    _ change: @escaping () -> Void,
    after done: @escaping () -> Void = {}
  ) {
    UIView.animate(
      springDuration: duration,
      bounce: 0,
      options: [.beginFromCurrentState, .allowUserInteraction],
      animations: change
    ) { _ in done() }
  }
}
