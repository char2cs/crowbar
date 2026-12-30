import UIKit

@MainActor
struct CoverMoves {
  typealias Done = () -> Void

  static let animated = Self(
    present: { $1.present($0, animated: true, completion: $2) },
    dismiss: { $0.dismiss(animated: true, completion: $1) }
  )

  let present: (UIViewController, UIViewController, @escaping Done) -> Void
  let dismiss: (UIViewController, @escaping Done) -> Void
}
