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
    subviews.contains { $0.isUserInteractionEnabled && $0.frame.contains(point) }
  }
}
