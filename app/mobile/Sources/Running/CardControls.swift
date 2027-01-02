import UIKit

final class CardControls: UIView {
  private static let name = "new-thread"
  private static let usual: CGFloat = 50
  private static let largest = UIContentSizeCategory.extraExtraExtraLarge
  private static let icon: CGFloat = 16
  private static let gap: CGFloat = 6
  private static let side: CGFloat = 26
  private static let size: CGFloat = 15
  private static let gone: CGFloat = 0.4
  private static let half: CGFloat = 0.5

  let chevron = UIButton(configuration: .glass())
  let start: UIButton
  let offer = UIView()
  let plus = UIImageView()
  let words = UILabel()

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
    start.configuration?.cornerStyle = .capsule
    plus.image = symbols.image(.own(.plus), side: Self.icon)
    plus.tintColor = .white
    words.textColor = .white
    Self.letter(words)
    plus.isUserInteractionEnabled = false
    words.isUserInteractionEnabled = false
    words.isAccessibilityElement = false
    offer.addSubview(start)
    offer.addSubview(plus)
    offer.addSubview(words)
    addSubview(chevron)
    addSubview(offer)
    registerForTraitChanges(GlassText.traits) { (controls: CardControls, _) in
      Self.letter(controls.words)
      controls.setNeedsLayout()
    }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func height(for traits: UITraitCollection) -> CGFloat {
    let asked = traits.preferredContentSizeCategory
    let size = asked > largest ? largest : asked
    let held = UITraitCollection(preferredContentSizeCategory: size)
    let metrics = UIFontMetrics(forTextStyle: .body)
    return max(usual, metrics.scaledValue(for: usual, compatibleWith: held))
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
    let text = words.sizeThatFits(bounds.size).width.rounded(.up)
    let lead = Self.side + Self.icon + Self.gap
    let width = min(lead + text + Self.side, bounds.width - side - Self.gap)
    offer.frame = CGRect(x: bounds.width - width, y: 0, width: width, height: side)
    start.frame = offer.bounds
    plus.frame = CGRect(
      x: Self.side,
      y: (side - Self.icon) * Self.half,
      width: Self.icon,
      height: Self.icon
    )
    words.frame = CGRect(x: lead, y: 0, width: width - lead - Self.side, height: side)
  }

  func show(_ title: String) {
    words.text = title
    start.accessibilityLabel = title
    setNeedsLayout()
  }

  func follow(_ ink: UIColor) {
    words.textColor = ink
    plus.tintColor = ink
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
    UIView.addKeyframe(
      withRelativeStartTime: span.start,
      relativeDuration: span.length
    ) { [offer = self.offer] in
      offer.alpha = seen
    }
  }

  private static func letter(_ label: UILabel) {
    let plain = CrowbarFont.uiFont(size: size, weight: .semibold)
    label.font = UIFontMetrics(forTextStyle: .body)
      .scaledFont(for: plain, compatibleWith: label.traitCollection)
  }
}
