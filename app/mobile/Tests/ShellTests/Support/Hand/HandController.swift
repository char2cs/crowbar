import UIKit

@testable import Crowbar

final class HandController: UIViewController {
  static let moves = CoverMoves(
    present: { ($1 as? HandController)?.show($0, $2) },
    dismiss: { ($0 as? HandController)?.lose($1) },
    wait: { ($0 as? HandController)?.hold($1) ?? false },
    next: { $0() }
  )

  var refuses = false
  var turns = false
  private(set) var shown: UIViewController?
  private weak var below: UIViewController?
  private var arrived: CoverMoves.Done?

  override var presentedViewController: UIViewController? { shown }
  override var presentingViewController: UIViewController? { below }

  func arrive() {
    let done = arrived
    arrived = nil
    done?()
  }

  func lose(_ done: CoverMoves.Done? = nil) {
    shown = nil
    arrived = done
  }

  private func hold(_ done: @escaping CoverMoves.Done) -> Bool {
    if turns { arrived = done }
    return turns
  }

  private func show(
    _ controller: UIViewController,
    _ done: @escaping CoverMoves.Done
  ) {
    guard !refuses else { return }
    shown = controller
    (controller as? HandController)?.below = self
    arrived = done
  }
}
