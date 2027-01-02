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
    let width = max(0, bounds.width - Self.inside - Self.inside)
    field.frame = CGRect(x: Self.inside, y: 0, width: width, height: bounds.height)
  }

  func show(
    _ placeholder: String,
    at scale: CGFloat
  ) {
    field.font = CrowbarFont.uiFont(size: Self.words * scale, weight: .medium)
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
