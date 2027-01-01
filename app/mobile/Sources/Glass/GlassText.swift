import UIKit

final class GlassText: UILabel {
  static let traits: [UITrait] = [UITraitPreferredContentSizeCategory.self]
  private static let wordSize: CGFloat = 15
  private static let nameSize: CGFloat = 19

  init(_ font: UIFont) {
    super.init(frame: .zero)
    self.font = font
    adjustsFontForContentSizeCategory = true
    maximumContentSizeCategory = .extraExtraExtraLarge
    textColor = tintColor
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func word() -> GlassText {
    let font = CrowbarFont.uiFont(size: wordSize, weight: .medium)
    return GlassText(UIFontMetrics(forTextStyle: .subheadline).scaledFont(for: font))
  }

  static func plain() -> GlassText {
    let font = CrowbarFont.uiFont(size: wordSize, weight: .regular)
    return GlassText(UIFontMetrics(forTextStyle: .subheadline).scaledFont(for: font))
  }

  static func name() -> GlassText {
    let font = CrowbarFont.headingFont(size: nameSize)
    return GlassText(UIFontMetrics(forTextStyle: .title3).scaledFont(for: font))
  }

  override func tintColorDidChange() {
    super.tintColorDidChange()
    textColor = tintColor
  }
}
