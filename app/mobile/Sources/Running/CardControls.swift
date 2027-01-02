import UIKit

final class CardControls: UIView {
  private static let name = "new-thread"
  private static let usual: CGFloat = 50
  private static let largest = UIContentSizeCategory.extraExtraExtraLarge
  private static let icon: CGFloat = 16
  private static let gap: CGFloat = 6
  private static let side: CGFloat = 26
  private static let words: CGFloat = 15
  private static let gone: CGFloat = 0.4
  private static let half: CGFloat = 0.5

  let chevron = UIButton(configuration: .glass())
  let start: UIButton

  init(
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    start = UIButton(
      configuration: .prominentGlass(),
      primaryAction: UIAction { _ in say(.newThread) }
    )
    super.init(frame: .zero)
    chevron.configuration?.image = symbols.image(.own(.caretDown), side: Self.icon)
    chevron.configuration?.cornerStyle = .capsule
    start.accessibilityIdentifier = Self.name
    start.configuration?.image = symbols.image(.own(.plus), side: Self.icon)
    start.configuration?.imagePadding = Self.gap
    start.configuration?.contentInsets = .init(
      top: 0,
      leading: Self.side,
      bottom: 0,
      trailing: Self.side
    )
    start.configuration?.cornerStyle = .capsule
    Self.letter(start)
    addSubview(chevron)
    addSubview(start)
    registerForTraitChanges(GlassText.traits) { (controls: CardControls, _) in
      Self.letter(controls.start)
    }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func height(for traits: UITraitCollection) -> CGFloat {
    let asked = traits.preferredContentSizeCategory
    let size = asked > largest ? largest : asked
    let held = UITraitCollection(preferredContentSizeCategory: size)
    return max(usual, UIFontMetrics(forTextStyle: .body).scaledValue(for: usual, compatibleWith: held))
  }

  static func span(
    from: CGFloat,
    to: CGFloat
  ) -> (start: Double, length: Double) {
    guard from != to else { return (0, 0) }
    let edge = min(max((gone - from) / (to - from), 0), 1)
    return to > from ? (0, edge) : (edge, 1 - edge)
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    let side = bounds.height
    chevron.bounds = CGRect(x: 0, y: 0, width: side, height: side)
    chevron.center = CGPoint(x: side * Self.half, y: side * Self.half)
    let width = min(start.sizeThatFits(bounds.size).width, bounds.width - side - Self.gap)
    start.frame = CGRect(x: bounds.width - width, y: 0, width: width, height: side)
  }

  func show(_ title: String) {
    start.configuration?.title = title
    start.accessibilityLabel = title
    setNeedsLayout()
  }

  func follow(_ ink: UIColor) {
    start.configuration?.baseForegroundColor = ink
  }

  func turn(_ progress: CGFloat) {
    let raised = min(max(progress, 0), 1)
    chevron.transform = CGAffineTransform(rotationAngle: .pi * (1 - raised))
  }

  func fade(
    from: CGFloat,
    to: CGFloat
  ) {
    let seen = max(0, min(1, 1 - to / Self.gone))
    let span = Self.span(from: from, to: to)
    UIView.animateKeyframes(withDuration: 0, delay: 0) { [weak self] in
      self?.keyframe(seen, over: span)
    }
  }

  private func keyframe(
    _ seen: CGFloat,
    over span: (start: Double, length: Double)
  ) {
    UIView.addKeyframe(withRelativeStartTime: span.start, relativeDuration: span.length) { [start = self.start] in
      start.alpha = seen
    }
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
}
