import UIKit

final class RunningHeading: UIView {
  private static let side: CGFloat = 20
  private static let mark: CGFloat = 20
  private static let gap: CGFloat = 9
  private static let words: CGFloat = 14
  private static let half: CGFloat = 0.5

  let name = UILabel()
  private(set) var tile: RunningTileView?
  private var margin: CGFloat = 0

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
    in style: RunningStyle,
    symbols: SymbolShelf
  ) {
    let size = Self.words * CGFloat(style.text.scale)
    name.font = CrowbarFont.uiFont(size: size, weight: .semibold)
    name.textColor = RunningRowView.ink(.muted, in: style.colors)
    name.text = space.name
    tile?.removeFromSuperview()
    let drawn = RunningTileView(space.tile, colors: style.colors, symbols: symbols)
    drawn.transform = CGAffineTransform(
      scaleX: Self.mark / RunningTileView.side,
      y: Self.mark / RunningTileView.side
    )
    tile = drawn
    margin = drawn.margin * Self.mark / RunningTileView.side
    addSubview(drawn)
    accessibilityLabel = space.name
    setNeedsLayout()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    let middle = Self.side + Self.mark * Self.half - margin
    tile?.center = CGPoint(x: middle, y: bounds.midY)
    let left = Self.side + Self.mark + Self.gap
    let width = bounds.width - left - Self.side
    name.frame = CGRect(x: left, y: 0, width: width, height: bounds.height)
  }
}
