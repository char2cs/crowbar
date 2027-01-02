import UIKit

final class CardLabel: UIView {
  private static let usual: CGFloat = 28
  private static let size: CGFloat = 13
  private static let side = CardShape.inset
  private static let wave: CGFloat = 20
  private static let fewest: CGFloat = 3
  private static let gap: CGFloat = 9
  private static let high: CGFloat = 9
  private static let half: CGFloat = 0.5
  private static let faint: CGFloat = 0.26

  let words = UILabel()
  let before = CardRule(frame: .zero)
  let after = CardRule(frame: .zero)
  private var scale: CGFloat = 1

  override init(frame: CGRect) {
    super.init(frame: frame)
    isUserInteractionEnabled = false
    accessibilityTraits = .header
    words.textColor = .secondaryLabel
    words.isAccessibilityElement = false
    ink(.label)
    for part in [before, words, after] { addSubview(part) }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func height(at scale: CGFloat) -> CGFloat {
    usual * scale
  }

  func show(
    _ text: String?,
    at next: CGFloat
  ) {
    scale = next
    isAccessibilityElement = text != nil
    accessibilityLabel = text
    words.font = CrowbarFont.uiFont(size: Self.size * next, weight: .medium)
    text.map { words.text = $0 }
    setNeedsLayout()
  }

  func follow(_ colors: Palette) {
    words.textColor = colors.quiet.ink
    ink(colors.text.ink)
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    let wide = min(words.sizeThatFits(bounds.size).width.rounded(.up), bounds.width)
    words.frame = CGRect(
      x: (bounds.width - wide) * Self.half,
      y: 0,
      width: wide,
      height: bounds.height
    )
    let side = Self.side
    let long = max(0, words.frame.minX - side - Self.gap * scale)
    let high = Self.high * scale
    let top = bounds.midY - high * Self.half
    before.frame = CGRect(x: side, y: top, width: long, height: high)
    after.frame = CGRect(x: bounds.width - side - long, y: top, width: long, height: high)
    let isTooShort = long < Self.fewest * Self.wave * scale
    for rule in [before, after] {
      rule.scale = scale
      rule.isHidden = isTooShort
    }
  }

  private func ink(_ text: UIColor) {
    for rule in [before, after] {
      rule.stroke.strokeColor = text.withAlphaComponent(Self.faint).cgColor
    }
  }
}
