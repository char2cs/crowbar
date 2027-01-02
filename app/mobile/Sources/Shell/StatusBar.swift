import UIKit

@MainActor
final class StatusBar: UIScrollView, UIScrollViewDelegate {
  private static let way: CGFloat = 1

  private let say: Message.Say

  init(
    over host: UIView,
    say: @escaping Message.Say
  ) {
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

  func scrollViewShouldScrollToTop(_ scrollView: UIScrollView) -> Bool {
    say(.scrollToTop)
    return false
  }
}
