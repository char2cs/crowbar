import CoreGraphics

extension Area {
  init(_ rect: CGRect) {
    self.init(
      left: rect.minX,
      top: rect.minY,
      width: rect.width,
      height: rect.height
    )
  }
}
