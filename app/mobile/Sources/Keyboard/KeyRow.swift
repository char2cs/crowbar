import UIKit

final class KeyRow: UIScrollView {
  private static let bar: CGFloat = 52

  private let keys = UIStackView()
  private let say: Message.Say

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
    ])
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func follow(_ items: [ActionButton]) {
    for key in keys.arrangedSubviews { key.removeFromSuperview() }
    for item in items { keys.addArrangedSubview(button(item)) }
    isUserInteractionEnabled = !items.isEmpty
  }

  private func button(_ item: ActionButton) -> UIButton {
    let say = say
    var shape: UIButton.Configuration = item.role == .main ? .prominentGlass() : .glass()
    shape.title = item.title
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
