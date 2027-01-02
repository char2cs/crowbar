import UIKit

final class CardControls: UIView {
  private static let name = "new-thread"
  private static let usual: CGFloat = 50
  private static let largest: CGFloat = 23
  private static let plain: CGFloat = 17
  private static let most = largest / plain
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
    words.adjustsFontSizeToFitWidth = true
    plus.isUserInteractionEnabled = false
    words.isUserInteractionEnabled = false
    words.isAccessibilityElement = false
    offer.addSubview(start)
    offer.addSubview(plus)
    offer.addSubview(words)
    addSubview(chevron)
    addSubview(offer)
    letter(at: 1)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func height(at scale: CGFloat) -> CGFloat {
    max(usual, usual * min(scale, most))
  }

  static func span(
    from before: CGFloat,
    to after: CGFloat
  ) -> (start: Double, length: Double) {
    guard before != after else { return (0, 0) }
    let edge = min(max((gone - before) / (after - before), 0), 1)
    return after > before ? (0, edge) : (edge, 1 - edge)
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

  func show(
    _ title: String,
    at scale: CGFloat
  ) {
    words.text = title
    letter(at: scale)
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
    from before: CGFloat,
    to after: CGFloat
  ) {
    let seen = max(0, min(1, 1 - after / Self.gone))
    let span = Self.span(from: before, to: after)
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

  private func letter(at scale: CGFloat) {
    let size = Self.size * min(scale, Self.most)
    words.font = CrowbarFont.uiFont(size: size, weight: .semibold)
  }
}
