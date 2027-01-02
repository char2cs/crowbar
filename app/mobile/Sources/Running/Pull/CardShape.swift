import CoreGraphics

struct CardShape: Equatable {
  static let corner: CGFloat = 42
  static let inset: CGFloat = 20
  static let edge: CGFloat = 10
  private static let top: CGFloat = 58
  private static let sides: CGFloat = 2
  static let above: CGFloat = 10
  static let below = inset + 8

  let screen: CGSize
  let control: CGFloat
  var rows: CGFloat = 0
  var head: CGFloat = 0

  var closed: CGFloat {
    let listed = Self.above + head + rows + control + Self.below
    return rows == 0 ? control + Self.inset * Self.sides : listed
  }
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
