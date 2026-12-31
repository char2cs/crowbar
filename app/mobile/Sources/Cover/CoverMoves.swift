import UIKit

@MainActor
struct CoverMoves {
  typealias Done = @MainActor () -> Void

  static let animated = Self(
    present: { controller, top, done in top.present(controller, animated: true) { done() } },
    dismiss: { below, done in below.dismiss(animated: true) { done() } },
    wait: { controller, done in
      let running = controller.transitionCoordinator
      return running?.animate(alongsideTransition: nil) { _ in done() } ?? false
    },
    next: { step in Task { @MainActor in step() } }
  )

  let present: (UIViewController, UIViewController, @escaping Done) -> Void
  let dismiss: (UIViewController, @escaping Done) -> Void
  let wait: (UIViewController, @escaping Done) -> Bool
  let next: (@escaping Done) -> Void
}
