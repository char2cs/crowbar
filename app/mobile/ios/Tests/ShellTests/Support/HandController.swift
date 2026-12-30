import UIKit

@testable import Crowbar

final class HandController: UIViewController {
  static let moves = CoverMoves(
    present: { ($1 as? HandController)?.show($0, $2) },
    dismiss: { ($0 as? HandController)?.lose($1) }
  )

  private(set) var shown: UIViewController?
  private weak var below: UIViewController?
  private var arrived: (() -> Void)?

  override var presentedViewController: UIViewController? { shown }
  override var presentingViewController: UIViewController? { below }

  func arrive() {
    let done = arrived
    arrived = nil
    done?()
  }

  func lose(_ done: (() -> Void)? = nil) {
    shown = nil
    arrived = done
  }

  private func show(
    _ controller: UIViewController,
    _ done: @escaping () -> Void
  ) {
    shown = controller
    (controller as? HandController)?.below = self
    arrived = done
  }
}
