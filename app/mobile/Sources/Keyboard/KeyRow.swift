import UIKit

final class KeyRow: UIScrollView {
  private static let bar: CGFloat = 52

  private let keys = UIStackView()
  private lazy var length = keys.widthAnchor.constraint(equalToConstant: 0)
  private let say: Message.Say
  private var items: [ActionButton] = []
  private var words: UIColor?

  private var step: CGFloat {
    let widest = keys.arrangedSubviews.map(\.intrinsicContentSize.width).max() ?? 0
    let least = max(widest, Metric.tapTarget) + Spacing.small
    let sides = adjustedContentInset.left + adjustedContentInset.right
    let room = bounds.width - sides - Spacing.small
    return room > least ? room / (room / least).rounded(.down) : least
  }

  var height: Double { keys.arrangedSubviews.isEmpty ? 0 : Self.bar }

  init(
    in host: UIView,
    above guide: UILayoutGuide,
    say: @escaping Message.Say
  ) {
    self.say = say
    super.init(frame: .zero)
    isHidden = true
    showsHorizontalScrollIndicator = false
    scrollsToTop = false
    delegate = self
    length.priority = .defaultHigh
    keys.distribution = .fillEqually
    keys.spacing = Spacing.small
    keys.alignment = .center
    host.addSubview(self)
    addSubview(keys)
    translatesAutoresizingMaskIntoConstraints = false
    keys.translatesAutoresizingMaskIntoConstraints = false
    NSLayoutConstraint.activate([
      leadingAnchor.constraint(equalTo: host.leadingAnchor),
      trailingAnchor.constraint(equalTo: host.trailingAnchor),
      bottomAnchor.constraint(equalTo: guide.topAnchor),
      heightAnchor.constraint(equalToConstant: Self.bar),
    ])
    holdTheKeys()
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    length.constant = max(0, CGFloat(items.count) * step - Spacing.small)
    super.layoutSubviews()
  }

  private func holdTheKeys() {
    NSLayoutConstraint.activate([
      keys.leadingAnchor.constraint(
        equalTo: contentLayoutGuide.leadingAnchor,
        constant: Spacing.small
      ),
      keys.trailingAnchor.constraint(
        equalTo: contentLayoutGuide.trailingAnchor,
        constant: -Spacing.small
      ),
      keys.topAnchor.constraint(equalTo: contentLayoutGuide.topAnchor),
      keys.bottomAnchor.constraint(equalTo: contentLayoutGuide.bottomAnchor),
      keys.heightAnchor.constraint(equalTo: frameLayoutGuide.heightAnchor),
      length,
    ])
  }

  func follow(_ items: [ActionButton]) {
    self.items = items
    for key in keys.arrangedSubviews { key.removeFromSuperview() }
    for item in items { keys.addArrangedSubview(button(item)) }
    setNeedsLayout()
  }

  func follow(_ words: UIColor) {
    guard words != self.words else { return }
    self.words = words
    follow(items)
  }

  private func button(_ item: ActionButton) -> UIButton {
    let say = say
    let isMain = item.role == .main
    var shape: UIButton.Configuration = isMain ? .prominentGlass() : .glass()
    shape.title = item.title
    shape.contentInsets.leading = Spacing.tight
    shape.contentInsets.trailing = Spacing.tight
    if isMain { shape.baseForegroundColor = words }
    let button = UIButton(
      configuration: shape,
      primaryAction: UIAction { _ in say(.press(id: item.id)) }
    )
    button.isEnabled = item.enabled
    button.accessibilityIdentifier = item.id
    button.maximumContentSizeCategory = .extraExtraLarge
    for side in [button.widthAnchor, button.heightAnchor] {
      side.constraint(greaterThanOrEqualToConstant: Metric.tapTarget).isActive = true
    }
    return button
  }
}

extension KeyRow: UIScrollViewDelegate {
  func scrollViewWillEndDragging(
    _ scrollView: UIScrollView,
    withVelocity velocity: CGPoint,
    targetContentOffset target: UnsafeMutablePointer<CGPoint>
  ) {
    let start = adjustedContentInset.left
    let passed = ((target.pointee.x + start) / step).rounded()
    target.pointee.x = passed * step - start
  }
}
