import UIKit

@MainActor
final class NewThreadButton {
  private static let icon = Symbol.own(.plus)
  private static let name = "new-thread"
  private static let wide: CGFloat = 2

  let button: UIButton
  private let image: UIImage?

  init(
    in host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    image = symbols.image(Self.icon, side: SymbolSize.large)
    button = UIButton(
      configuration: .prominentGlass(),
      primaryAction: UIAction { _ in say(.newThread) }
    )
    button.isHidden = true
    button.accessibilityIdentifier = Self.name
    button.configuration?.image = image
    button.configuration?.imagePadding = Spacing.snug
    button.configuration?.cornerStyle = .capsule
    host.insertSubview(button, at: 0)
  }

  func show(_ request: NewThreadRequest) {
    let frame = request.frame.rect
    let title = frame.width > Self.wide * frame.height ? request.title : nil
    UIView.performWithoutAnimation {
      if button.configuration?.title != title { button.configuration?.title = title }
      button.accessibilityLabel = request.title
      button.isHidden = false
      button.frame = frame
      button.layoutIfNeeded()
    }
  }

  func follow(_ words: UIColor) {
    button.configuration?.baseForegroundColor = words
  }

  func hide() {
    button.isHidden = true
  }
}
