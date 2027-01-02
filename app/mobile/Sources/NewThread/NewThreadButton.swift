import UIKit

@MainActor
final class NewThreadButton {
  private static let icon = Symbol.own(.plus)
  private static let name = "new-thread"
  private static let wide: CGFloat = 2
  private static let plus: CGFloat = 16
  private static let gap: CGFloat = 8
  private static let words: CGFloat = 15

  let button: UIButton
  private let round: UIImage?
  private let small: UIImage?

  init(
    in host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    round = symbols.image(Self.icon, side: SymbolSize.large)
    small = symbols.image(Self.icon, side: Self.plus)
    button = UIButton(
      configuration: .prominentGlass(),
      primaryAction: UIAction { _ in say(.newThread) }
    )
    button.isHidden = true
    button.accessibilityIdentifier = Self.name
    button.configuration?.image = round
    button.configuration?.imagePadding = Self.gap
    button.configuration?.contentInsets = .zero
    button.configuration?.cornerStyle = .capsule
    Self.letter(button)
    button.registerForTraitChanges(GlassText.traits) { (button: UIButton, _) in
      Self.letter(button)
    }
    host.insertSubview(button, at: 0)
  }

  func show(_ request: NewThreadRequest) {
    let frame = request.frame.rect
    let title = frame.width > Self.wide * frame.height ? request.title : nil
    UIView.performWithoutAnimation {
      if button.configuration?.title != title { draw(title) }
      button.accessibilityLabel = request.title
      button.isHidden = false
      button.frame = frame
      button.layoutIfNeeded()
    }
  }

  private func draw(_ title: String?) {
    button.configuration?.title = title
    button.configuration?.image = title == nil ? round : small
  }

  private static func letter(_ button: UIButton) {
    let plain = CrowbarFont.uiFont(size: words, weight: .semibold)
    let font = UIFontMetrics(forTextStyle: .body)
      .scaledFont(for: plain, compatibleWith: button.traitCollection)
    button.configuration?.titleTextAttributesTransformer = .init { words in
      var lettered = words
      lettered.font = font
      return lettered
    }
  }

  func follow(_ words: UIColor) {
    button.configuration?.baseForegroundColor = words
  }

  func hide() {
    button.isHidden = true
  }
}
