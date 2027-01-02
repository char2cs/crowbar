import CoreGraphics

struct CardShape: Equatable {
  static let corner: CGFloat = 42
  static let inset: CGFloat = 17
  private static let edge: CGFloat = 10
  private static let top: CGFloat = 58
  private static let sides: CGFloat = 2

  let screen: CGSize
  let control: CGFloat

  var closed: CGFloat { control + Self.inset * Self.sides }
  var travel: CGFloat { screen.height - Self.top - Self.edge - closed }

  func frame(at progress: CGFloat) -> CGRect {
    let height = closed + travel * progress
    return CGRect(
      x: Self.edge,
      y: screen.height - Self.edge - height,
      width: screen.width - Self.edge * Self.sides,
      height: height
    )
  }

  func progress(of height: CGFloat) -> CGFloat {
    travel > 0 ? (height - closed) / travel : 0
  }
}
