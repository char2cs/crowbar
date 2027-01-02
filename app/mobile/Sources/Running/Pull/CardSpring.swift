import UIKit

@MainActor
enum CardSpring {
  private static let response: TimeInterval = 0.34
  private static let faded: TimeInterval = 0.25

  static func run(
    on view: UIView,
    push: CGFloat,
    isStill: () -> Bool = { UIAccessibility.isReduceMotionEnabled },
    _ change: @escaping () -> Void
  ) -> UIViewPropertyAnimator? {
    guard !isStill() else {
      UIView.transition(
        with: view,
        duration: faded,
        options: .transitionCrossDissolve,
        animations: { UIView.performWithoutAnimation(change) }
      )
      return nil
    }
    let spring = UISpringTimingParameters(
      duration: response,
      bounce: 0,
      initialVelocity: CGVector(dx: 0, dy: push)
    )
    let settling = UIViewPropertyAnimator(duration: response, timingParameters: spring)
    settling.addAnimations(change)
    settling.startAnimation()
    return settling
  }
}
