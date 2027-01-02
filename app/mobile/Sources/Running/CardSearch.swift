import UIKit

final class CardSearch: UIView {
  private static let corner: CGFloat = 25
  private static let inside: CGFloat = 17
  private static let words: CGFloat = 17
  private static let most: CGFloat = 23 / words
  private static let icon: CGFloat = 16
  private static let gap: CGFloat = 9
  private static let half: CGFloat = 0.5

  let field = UITextField()
  let glyph = UIImageView()
  private let say: Message.Say
  private var quiet = UIColor.secondaryLabel
  private var placeholder = ""

  init(
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.say = say
    super.init(frame: .zero)
    backgroundColor = .secondarySystemGroupedBackground
    layer.cornerCurve = .continuous
    glyph.image = symbols.image(.own(.magnifyingGlass), side: Self.icon)
    glyph.tintColor = quiet
    field.clearButtonMode = .always
    field.autocorrectionType = .no
    field.returnKeyType = .search
    field.addAction(UIAction { [weak self] _ in self?.seek() }, for: .editingChanged)
    addSubview(glyph)
    addSubview(field)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    layer.cornerRadius = min(Self.corner, bounds.height * Self.half)
    glyph.frame = CGRect(
      x: Self.inside,
      y: (bounds.height - Self.icon) * Self.half,
      width: Self.icon,
      height: Self.icon
    )
    let left = Self.inside + Self.icon + Self.gap
    let width = max(0, bounds.width - left - Self.inside)
    field.frame = CGRect(x: left, y: 0, width: width, height: bounds.height)
  }

  func show(
    _ placeholder: String,
    at scale: CGFloat
  ) {
    self.placeholder = placeholder
    field.font = CrowbarFont.uiFont(size: Self.words * min(scale, Self.most), weight: .medium)
    field.accessibilityLabel = placeholder
    hint()
  }

  func follow(_ colors: Palette) {
    backgroundColor = colors.raised.ink
    field.textColor = colors.text.ink
    quiet = colors.quiet.ink
    glyph.tintColor = quiet
    hint()
  }

  func rest() {
    field.resignFirstResponder()
    guard field.text?.isEmpty == false else { return }
    field.text = ""
    seek()
  }

  private func hint() {
    field.attributedPlaceholder = NSAttributedString(
      string: placeholder,
      attributes: [.foregroundColor: quiet]
    )
  }

  private func seek() {
    say(.seekRunning(text: field.text ?? ""))
  }
}
