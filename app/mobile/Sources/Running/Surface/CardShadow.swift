import UIKit

@MainActor
enum CardShadow {
  private struct Cast {
    let drop: CGFloat
    let blur: CGFloat
    let spread: CGFloat
    let share: CGFloat
  }

  static let reach: CGFloat = 48
  private static let far = Cast(drop: 12, blur: 36, spread: -14, share: 0.4)
  private static let near = Cast(drop: 1, blur: 3, spread: 0, share: 0.12)
  private static let sides: CGFloat = 2

  static func picture() -> UIImage {
    let held = reach + CardShape.corner
    let side = held * sides + 1
    let size = CGSize(width: side, height: side)
    let box = CGRect(origin: .zero, size: size).insetBy(dx: reach, dy: reach)
    let picture = UIGraphicsImageRenderer(size: size)
      .image { drawing in
        for cast in [far, near] { paint(cast, around: box, in: drawing.cgContext) }
        drawing.cgContext.setBlendMode(.clear)
        outline(box).fill()
      }
    let caps = UIEdgeInsets(top: held, left: held, bottom: held, right: held)
    return picture.resizableImage(withCapInsets: caps, resizingMode: .stretch)
  }

  private static func paint(
    _ cast: Cast,
    around box: CGRect,
    in context: CGContext
  ) {
    context.saveGState()
    context.setShadow(
      offset: CGSize(width: 0, height: cast.drop),
      blur: cast.blur,
      color: UIColor.black.withAlphaComponent(cast.share).cgColor
    )
    UIColor.black.setFill()
    outline(box.insetBy(dx: -cast.spread, dy: -cast.spread)).fill()
    context.restoreGState()
  }

  private static func outline(_ box: CGRect) -> UIBezierPath {
    UIBezierPath(roundedRect: box, cornerRadius: CardShape.corner)
  }
}
