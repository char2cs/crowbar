import UIKit

@MainActor
final class StatusBar: UIScrollView, UIScrollViewDelegate {
  private static let way: CGFloat = 1

  private let card: RunningCard
  private let say: Message.Say

  init(
    over host: UIView,
    card: RunningCard,
    say: @escaping Message.Say
  ) {
    self.card = card
    self.say = say
    super.init(frame: CGRect(x: 0, y: 0, width: host.bounds.width, height: 0))
    autoresizingMask = .flexibleWidth
    contentInsetAdjustmentBehavior = .never
    isAccessibilityElement = false
    contentSize = CGSize(width: Self.way, height: Self.way)
    contentOffset = CGPoint(x: 0, y: Self.way)
    delegate = self
    host.addSubview(self)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  private func lead() {
    guard card.rest == .raised, !card.isHidden else { return say(.scrollToTop) }
    guard card.list.contentOffset.y > 0 else { return card.settle(to: .closed) }
    card.list.setContentOffset(.zero, animated: card.list.motion() == .spring)
  }

  func scrollViewShouldScrollToTop(_ scrollView: UIScrollView) -> Bool {
    lead()
    return false
  }
}
