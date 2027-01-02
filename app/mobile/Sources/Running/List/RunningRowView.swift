import UIKit

final class RunningRowView: UIControl {
  private static let side: CGFloat = 20
  private static let gap: CGFloat = 10
  private static let spinning: CGFloat = 18
  private static let names: CGFloat = 16
  private static let details: CGFloat = 13
  private static let half: CGFloat = 0.5

  let name = UILabel()
  let detail = UILabel()
  let spinner: DotSpinner
  private(set) var tile: RunningTileView?

  init(strip: DotStrip?) {
    spinner = DotSpinner(strip)
    super.init(frame: .zero)
    clipsToBounds = true
    isAccessibilityElement = true
    accessibilityTraits = .button
    for view in [name, detail, spinner] {
      view.isUserInteractionEnabled = false
      addSubview(view)
    }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func ink(
    _ tone: RunningPart.Tone,
    in colors: Palette?
  ) -> UIColor {
    switch tone {
    case .neutral: colors?.text.ink ?? .label
    case .muted: colors?.quiet.ink ?? .secondaryLabel
    case .waiting: colors?.waiting.ink ?? .systemOrange
    case .positive: colors?.positive.ink ?? .systemGreen
    case .negative: colors?.danger.ink ?? .systemRed
    case .accent: colors?.accent.ink ?? .tintColor
    }
  }

  func show(
    _ row: RunningRow,
    colors: Palette?,
    symbols: SymbolShelf
  ) {
    name.attributedText = written([row.name], size: Self.names, colors: colors)
    detail.attributedText = written(row.detail + row.badges, size: Self.details, colors: colors)
    tile?.removeFromSuperview()
    tile = row.tile.map { RunningTileView($0, colors: colors, symbols: symbols) }
    tile.map(addSubview)
    spinner.isHidden = !row.spins
    spinner.ink = Self.ink(.muted, in: colors)
    accessibilityLabel = row.name.text
    accessibilityValue = row.words
    setNeedsLayout()
    guard row.spins else { return spinner.rest() }
    spinner.turn()
  }

  func words(
    _ text: String,
    colors: Palette?
  ) {
    name.font = CrowbarFont.uiFont(size: Self.names, weight: .regular)
    name.textColor = Self.ink(.muted, in: colors)
    name.text = text
    detail.text = nil
    spinner.isHidden = true
    accessibilityLabel = text
    setNeedsLayout()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    var left = Self.side
    if let tile {
      tile.center = CGPoint(x: left + RunningTileView.side * Self.half, y: bounds.midY)
      left += RunningTileView.side + Self.gap
    }
    let right = bounds.width - Self.side - Self.spinning
    spinner.frame = CGRect(
      x: right,
      y: bounds.midY - Self.spinning * Self.half,
      width: Self.spinning,
      height: Self.spinning
    )
    place(from: left, width: right - Self.gap - left)
  }

  private func place(
    from left: CGFloat,
    width: CGFloat
  ) {
    let first = name.sizeThatFits(bounds.size).height
    let second = (detail.text ?? "").isEmpty ? 0 : detail.sizeThatFits(bounds.size).height
    let top = bounds.midY - (first + second) * Self.half
    name.frame = CGRect(x: left, y: top, width: width, height: first)
    detail.frame = CGRect(x: left, y: top + first, width: width, height: second)
  }

  private func written(
    _ parts: [RunningPart],
    size: CGFloat,
    colors: Palette?
  ) -> NSAttributedString {
    let written = NSMutableAttributedString()
    for (index, part) in parts.enumerated() {
      let text = index == 0 ? part.text : " " + part.text
      let looks: [NSAttributedString.Key: Any] = [
        .font: font(part.face, size: size),
        .foregroundColor: Self.ink(part.tone, in: colors),
      ]
      written.append(NSAttributedString(string: text, attributes: looks))
    }
    return written
  }

  private func font(
    _ face: RunningPart.Face,
    size: CGFloat
  ) -> UIFont {
    let plain =
      switch face {
      case .text: CrowbarFont.uiFont(size: size, weight: .medium)
      case .provisional: CrowbarFont.uiFont(size: size, weight: .regular)
      case .mono: UIFont.monospacedSystemFont(ofSize: size, weight: .regular)
      case .heading: CrowbarFont.headingFont(size: size)
      }
    let metrics = UIFontMetrics(forTextStyle: .body)
    return metrics.scaledFont(for: plain, compatibleWith: traitCollection)
  }
}
