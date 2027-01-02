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
  private static let farDrop: CGFloat = 12
  private static let farBlur: CGFloat = 36
  private static let farSpread: CGFloat = -14
  private static let farShare: CGFloat = 0.4
  private static let nearBlur: CGFloat = 3
  private static let nearShare: CGFloat = 0.12
  private static let far = Cast(drop: farDrop, blur: farBlur, spread: farSpread, share: farShare)
  private static let near = Cast(drop: 1, blur: nearBlur, spread: 0, share: nearShare)
  private static let sides: CGFloat = 2

  static func picture(corner: CGFloat) -> UIImage {
    let held = reach + corner
    let side = held * sides + 1
    let size = CGSize(width: side, height: side)
    let box = CGRect(origin: .zero, size: size).insetBy(dx: reach, dy: reach)
    let picture = UIGraphicsImageRenderer(size: size)
      .image { drawing in
        let context = drawing.cgContext
        context.addRect(CGRect(origin: .zero, size: size))
        context.addPath(outline(box, corner).cgPath)
        context.clip(using: .evenOdd)
        for cast in [far, near] { paint(cast, around: box, corner, in: context) }
      }
    let caps = UIEdgeInsets(top: held, left: held, bottom: held, right: held)
    return picture.resizableImage(withCapInsets: caps, resizingMode: .stretch)
  }

  private static func paint(
    _ cast: Cast,
    around box: CGRect,
    _ corner: CGFloat,
    in context: CGContext
  ) {
    context.saveGState()
    context.setShadow(
      offset: CGSize(width: 0, height: cast.drop),
      blur: cast.blur,
      color: UIColor.black.withAlphaComponent(cast.share).cgColor
    )
    UIColor.black.setFill()
    outline(box.insetBy(dx: -cast.spread, dy: -cast.spread), corner).fill()
    context.restoreGState()
  }

  private static func outline(
    _ box: CGRect,
    _ corner: CGFloat
  ) -> UIBezierPath {
    UIBezierPath(roundedRect: box, cornerRadius: corner)
  }
}
