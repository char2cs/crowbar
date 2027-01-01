import UIKit

class GlassLayer: UIView {
  private static let aboveWebPages: CGFloat = 1

  init(over host: UIView) {
    super.init(frame: host.bounds)
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    layer.zPosition = Self.aboveWebPages
    host.addSubview(self)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func point(
    inside point: CGPoint,
    with event: UIEvent?
  ) -> Bool {
    super.point(inside: point, with: event)
      && subviews.contains {
        $0.isUserInteractionEnabled && !$0.isHidden && $0.frame.contains(point)
      }
  }

  override func touchesBegan(
    _ touches: Set<UITouch>,
    with event: UIEvent?
  ) {}

  override func touchesMoved(
    _ touches: Set<UITouch>,
    with event: UIEvent?
  ) {}

  override func touchesEnded(
    _ touches: Set<UITouch>,
    with event: UIEvent?
  ) {}

  override func touchesCancelled(
    _ touches: Set<UITouch>,
    with event: UIEvent?
  ) {}
}
