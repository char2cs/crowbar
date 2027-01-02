import UIKit

@MainActor
enum CardSpring {
  private static let response: TimeInterval = 0.34
  private static let faded: TimeInterval = 0.25

  static func run(
    on view: UIView,
    push: CGFloat,
    motion: RunningMotion = .chosen(),
    _ change: @escaping () -> Void
  ) -> UIViewPropertyAnimator? {
    guard motion == .spring else {
      UIView.transition(
        with: view,
        duration: faded,
        options: .transitionCrossDissolve,
        animations: { still(view, change) }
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

  private static func still(
    _ view: UIView,
    _ change: () -> Void
  ) {
    UIView.performWithoutAnimation {
      CATransaction.begin()
      CATransaction.setDisableActions(true)
      change()
      view.layoutIfNeeded()
      CATransaction.commit()
    }
  }
}
