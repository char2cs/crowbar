import UIKit

@MainActor
final class HandAnimator: NSObject, UIDragAnimating {
  private var completions: [(UIViewAnimatingPosition) -> Void] = []

  func addAnimations(_ animations: @escaping () -> Void) {}

  func addCompletion(_ completion: @escaping (UIViewAnimatingPosition) -> Void) {
    completions.append(completion)
  }

  func finish() {
    for completion in completions { completion(.end) }
  }
}
