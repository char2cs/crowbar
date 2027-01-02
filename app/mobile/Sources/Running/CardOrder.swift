import UIKit

@MainActor
struct CardOrder {
  weak var header: UIView?

  func raise(_ card: UIView) {
    guard let header, let host = card.superview else { return }
    guard card.layer.zPosition != header.layer.zPosition else { return }
    card.layer.zPosition = header.layer.zPosition
    host.insertSubview(card, aboveSubview: header)
  }

  func lower(
    _ card: UIView,
    after motion: UIViewPropertyAnimator?
  ) {
    guard let motion else { return lower(card) }
    motion.addCompletion { [weak card] _ in
      guard let card else { return }
      lower(card)
    }
  }

  private func lower(_ card: UIView) {
    card.layer.zPosition = 0
    card.superview?.insertSubview(card, at: 0)
  }
}
