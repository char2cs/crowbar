import UIKit

@MainActor
enum CardSpring {
  static let response: TimeInterval = 0.34
  private static let faded: TimeInterval = 0.25

  static func settle(_ change: @escaping () -> Void) {
    UIView.animate(springDuration: response, bounce: 0, animations: change)
  }

  static func fade(
    on view: UIView,
    _ change: () -> Void
  ) {
    let host = view.window == nil ? nil : view.superview
    let old = host?.snapshotView(afterScreenUpdates: false)
    still(view, change)
    guard let old, let host else { return }
    old.isUserInteractionEnabled = false
    old.layer.zPosition = view.layer.zPosition
    host.insertSubview(old, aboveSubview: view)
    UIView.animate(
      withDuration: faded,
      animations: { old.alpha = 0 },
      completion: { _ in old.removeFromSuperview() }
    )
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
