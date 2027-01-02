import UIKit

final class RunningHeading: UIView {
  private static let side: CGFloat = 20
  private static let mark: CGFloat = 20
  private static let gap: CGFloat = 9
  private static let words: CGFloat = 14
  private static let half: CGFloat = 0.5

  let name = UILabel()
  private(set) var tile: RunningTileView?

  override init(frame: CGRect) {
    super.init(frame: frame)
    clipsToBounds = true
    isAccessibilityElement = true
    accessibilityTraits = .header
    addSubview(name)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func show(
    _ space: RunningSpace,
    colors: Palette?,
    symbols: SymbolShelf
  ) {
    let plain = CrowbarFont.uiFont(size: Self.words, weight: .semibold)
    name.font = UIFontMetrics(forTextStyle: .subheadline)
      .scaledFont(for: plain, compatibleWith: traitCollection)
    name.textColor = RunningRowView.ink(.muted, in: colors)
    name.text = space.name
    tile?.removeFromSuperview()
    let drawn = RunningTileView(space.tile, colors: colors, symbols: symbols)
    drawn.transform = CGAffineTransform(
      scaleX: Self.mark / RunningTileView.side,
      y: Self.mark / RunningTileView.side
    )
    tile = drawn
    addSubview(drawn)
    accessibilityLabel = space.name
    setNeedsLayout()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    tile?.center = CGPoint(x: Self.side + Self.mark * Self.half, y: bounds.midY)
    let left = Self.side + Self.mark + Self.gap
    let width = bounds.width - left - Self.side
    name.frame = CGRect(x: left, y: 0, width: width, height: bounds.height)
  }
}
