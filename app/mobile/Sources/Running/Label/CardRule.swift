import UIKit

final class CardRule: UIView {
  struct Arc: Equatable {
    let end: CGPoint
    let over: CGPoint
  }

  private static let long: CGFloat = 20
  private static let middle: CGFloat = 4.5
  private static let swing: CGFloat = 4
  private static let line: CGFloat = 1.6
  private static let half: CGFloat = 0.5
  private static let halves = 2

  var scale: CGFloat = 1 {
    didSet { setNeedsLayout() }
  }

  let stroke = CAShapeLayer()

  override init(frame: CGRect) {
    super.init(frame: frame)
    isUserInteractionEnabled = false
    stroke.fillColor = nil
    layer.addSublayer(stroke)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func arcs(across width: CGFloat) -> [Arc] {
    let waves = max(1, (width / long).rounded())
    let step = width / waves * half
    return (0..<Int(waves) * halves)
      .map { nth -> Arc in
        let side: CGFloat = nth.isMultiple(of: halves) ? 1 : -1
        let along = CGFloat(nth)
        return Arc(
          end: CGPoint(x: (along + 1) * step, y: middle),
          over: CGPoint(x: (along + half) * step, y: middle - side * swing)
        )
      }
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    guard scale > 0, bounds.width > 0 else {
      stroke.path = nil
      return
    }
    let path = UIBezierPath()
    path.move(to: CGPoint(x: 0, y: Self.middle))
    for arc in Self.arcs(across: bounds.width / scale) {
      path.addQuadCurve(to: arc.end, controlPoint: arc.over)
    }
    path.apply(CGAffineTransform(scaleX: scale, y: scale))
    stroke.lineWidth = Self.line * scale
    stroke.path = path.cgPath
  }
}
