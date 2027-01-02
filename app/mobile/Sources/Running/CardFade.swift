import UIKit

@MainActor
enum CardFade {
  private nonisolated static let half: Double = 0.5
  private nonisolated static let twice: CGFloat = 2

  nonisolated static func early(_ raised: CGFloat) -> CGFloat {
    max(0, 1 - raised * twice)
  }

  nonisolated static func late(_ raised: CGFloat) -> CGFloat {
    max(0, raised * twice - 1)
  }

  static func set(
    _ view: UIView,
    to alpha: CGFloat
  ) {
    let start = alpha > view.alpha ? half : 0
    UIView.animateKeyframes(withDuration: 0, delay: 0) { [weak view] in
      keyframe(view, to: alpha, from: start)
    }
  }

  private static func keyframe(
    _ view: UIView?,
    to alpha: CGFloat,
    from start: Double
  ) {
    UIView.addKeyframe(withRelativeStartTime: start, relativeDuration: half) { [weak view] in
      view?.alpha = alpha
    }
  }
}
