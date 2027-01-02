import UIKit

final class RunningRowView: UIControl {
  private enum Line {
    case name, detail
  }

  private static let side: CGFloat = 20
  private static let gap: CGFloat = 10
  private static let usual: CGFloat = 52
  private static let breath: CGFloat = 12
  private static let glyph: CGFloat = 24
  private static let drawn: CGFloat = 17
  private static let lines = 2
  private static let half: CGFloat = 0.5
  private static let apart: CGFloat = 2

  let name = UILabel()
  let detail = UILabel()
  let spinner = DotSpinner(nil)
  private(set) var tile: RunningTileView?
  private var text = RunningText.usual

  override init(frame: CGRect) {
    super.init(frame: frame)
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

  static func height(
    of row: RunningRow,
    across width: CGFloat,
    in text: RunningText
  ) -> CGFloat {
    let least = usual * CGFloat(text.scale)
    guard text.huge else { return least }
    let room = CGSize(width: room(across: width, beside: row, in: text), height: .infinity)
    let name = written([row.name], size: .name, in: RunningStyle(colors: nil, text: text))
    let detail = written(
      row.detail + row.badges,
      size: .detail,
      in: RunningStyle(colors: nil, text: text)
    )
    let tall =
      measured(name, in: room, line: text.nameLine)
      + measured(detail, in: room, line: text.detailLine)
    return max(least, tall + apart + breath * CGFloat(text.scale))
  }

  func show(
    _ row: RunningRow,
    in style: RunningStyle,
    symbols: SymbolShelf
  ) {
    text = style.text
    name.numberOfLines = style.text.huge ? Self.lines : 1
    detail.numberOfLines = name.numberOfLines
    name.attributedText = Self.written([row.name], size: .name, in: style)
    detail.attributedText = Self.written(row.detail + row.badges, size: .detail, in: style)
    tile?.removeFromSuperview()
    tile = row.tile.map { RunningTileView($0, colors: style.colors, symbols: symbols) }
    tile.map(addSubview)
    spinner.isHidden = row.dots == nil
    spinner.ink = Self.ink(.neutral, in: style.colors)
    row.dots.map(spinner.wear)
    accessibilityLabel = row.name.text
    accessibilityValue = row.words
    setNeedsLayout()
    guard row.dots != nil else { return spinner.rest() }
    spinner.turn()
  }

  func words(
    _ said: String,
    in style: RunningStyle
  ) {
    text = style.text
    let size = CGFloat(style.text.name)
    name.numberOfLines = style.text.huge ? Self.lines : 1
    name.font = CrowbarFont.uiFont(size: size, weight: .regular)
    name.textColor = Self.ink(.muted, in: style.colors)
    name.text = said
    detail.text = nil
    spinner.isHidden = true
    accessibilityLabel = said
    setNeedsLayout()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    var left = Self.side
    let grown = CGFloat(text.spinner) / Self.drawn
    if let tile {
      let side = Self.glyph * grown
      tile.transform = CGAffineTransform(scaleX: grown, y: grown)
      tile.center = CGPoint(x: left + side * Self.half, y: bounds.midY)
      left += side + CGFloat(text.gap)
    }
    let turning = CGFloat(text.spinner)
    let right = bounds.width - Self.side - turning
    spinner.frame = CGRect(
      x: right,
      y: bounds.midY - turning * Self.half,
      width: turning,
      height: turning
    )
    place(from: left, width: right - CGFloat(text.gap) - left)
  }

  private static func room(
    across width: CGFloat,
    beside row: RunningRow,
    in text: RunningText
  ) -> CGFloat {
    let grown = CGFloat(text.spinner) / drawn
    let tile = row.tile == nil ? 0 : glyph * grown + CGFloat(text.gap)
    return width - side - side - CGFloat(text.spinner) - CGFloat(text.gap) - tile
  }

  private static func measured(
    _ written: NSAttributedString,
    in room: CGSize,
    line: Double
  ) -> CGFloat {
    guard written.length > 0 else { return 0 }
    let bounds = written.boundingRect(with: room, options: .usesLineFragmentOrigin, context: nil)
    let most = CGFloat(line) * CGFloat(lines)
    return min(max(bounds.height.rounded(.up), CGFloat(line)), most)
  }

  private func place(
    from left: CGFloat,
    width: CGFloat
  ) {
    let room = CGSize(width: width, height: bounds.height)
    let first = name.sizeThatFits(room).height
    let second = (detail.text ?? "").isEmpty ? 0 : detail.sizeThatFits(room).height
    let between = second > 0 ? Self.apart : 0
    let top = bounds.midY - (first + between + second) * Self.half
    name.frame = CGRect(x: left, y: top, width: width, height: first)
    detail.frame = CGRect(x: left, y: top + first + between, width: width, height: second)
  }

  private static func written(
    _ parts: [RunningPart],
    size: Line,
    in style: RunningStyle
  ) -> NSAttributedString {
    let written = NSMutableAttributedString()
    for (index, part) in parts.enumerated() {
      let text = index == 0 ? part.text : " " + part.text
      let looks: [NSAttributedString.Key: Any] = [
        .font: font(part.face, on: size, in: style.text),
        .foregroundColor: ink(part.tone, in: style.colors),
      ]
      written.append(NSAttributedString(string: text, attributes: looks))
    }
    return written
  }

  private static func font(
    _ face: RunningPart.Face,
    on line: Line,
    in text: RunningText
  ) -> UIFont {
    let size = CGFloat(line == .name ? text.name : text.detail)
    let mono = CGFloat(line == .name ? text.monoName : text.monoDetail)
    let weight: UIFont.Weight = line == .name ? .medium : .regular
    return switch face {
    case .text: CrowbarFont.uiFont(size: size, weight: weight)
    case .provisional: slanted(CrowbarFont.uiFont(size: size, weight: weight))
    case .mono: UIFont.monospacedSystemFont(ofSize: mono, weight: weight)
    case .heading: CrowbarFont.headingFont(size: size)
    }
  }

  private static func slanted(_ font: UIFont) -> UIFont {
    let italic = font.fontDescriptor.withSymbolicTraits(.traitItalic)
    return italic.map { UIFont(descriptor: $0, size: 0) } ?? font
  }
}
