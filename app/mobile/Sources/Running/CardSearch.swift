import UIKit

final class CardSearch: UIVisualEffectView {
  private static let corner: CGFloat = 25
  private static let inside: CGFloat = 17
  private static let words: CGFloat = 17

  let field = UITextField()
  private let say: Message.Say

  init(say: @escaping Message.Say) {
    self.say = say
    super.init(effect: UIGlassEffect())
    cornerConfiguration = .capsule(maximumRadius: Self.corner)
    let plain = CrowbarFont.uiFont(size: Self.words, weight: .medium)
    field.font = UIFontMetrics(forTextStyle: .body).scaledFont(for: plain)
    field.adjustsFontForContentSizeCategory = true
    field.clearButtonMode = .always
    field.autocorrectionType = .no
    field.returnKeyType = .search
    field.addAction(UIAction { [weak self] _ in self?.seek() }, for: .editingChanged)
    contentView.addSubview(field)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    field.frame = bounds.insetBy(dx: Self.inside, dy: 0)
  }

  func show(_ placeholder: String) {
    field.placeholder = placeholder
    field.accessibilityLabel = placeholder
  }

  func rest() {
    field.resignFirstResponder()
    guard field.text?.isEmpty == false else { return }
    field.text = ""
    seek()
  }

  private func seek() {
    say(.seekRunning(text: field.text ?? ""))
  }
}
