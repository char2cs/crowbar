import UIKit

final class GlassMark: UIView {
  private static let side: CGFloat = 20
  private static let dotSide: CGFloat = 9
  private static let half: CGFloat = 0.5

  let spinner: DotSpinner
  let dot = UIView()

  override var intrinsicContentSize: CGSize { CGSize(width: Self.side, height: Self.side) }

  init(_ strip: DotStrip?) {
    spinner = DotSpinner(strip)
    super.init(frame: .zero)
    dot.alpha = 0
    dot.layer.cornerRadius = Self.dotSide * Self.half
    addSubview(spinner)
    addSubview(dot)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    spinner.frame = bounds
    dot.bounds.size = CGSize(width: Self.dotSide, height: Self.dotSide)
    dot.center = CGPoint(x: bounds.midX, y: bounds.midY)
  }

  override func tintColorDidChange() {
    super.tintColorDidChange()
    spinner.ink = tintColor
  }

  func turn() {
    spinner.alpha = 1
    dot.alpha = 0
    spinner.turn()
  }

  func light(_ color: UIColor?) {
    dot.backgroundColor = color
    spinner.alpha = 0
    dot.alpha = 1
    spinner.rest()
  }
}
