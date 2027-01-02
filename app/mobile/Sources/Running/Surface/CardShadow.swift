import SwiftUI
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
  static let tuck: CGFloat = 1
  private static let curved: CGFloat = 1.53
  private static let farDrop: CGFloat = 12
  private static let farBlur: CGFloat = 36
  private static let farSpread: CGFloat = -14
  private static let farShare: CGFloat = 0.4
  private static let nearBlur: CGFloat = 3
  private static let nearShare: CGFloat = 0.12
  private static let far = Cast(drop: farDrop, blur: farBlur, spread: farSpread, share: farShare)
  private static let near = Cast(drop: 1, blur: nearBlur, spread: 0, share: nearShare)
  private static let sides: CGFloat = 2

  static func extent(
    of corner: CGFloat,
    within height: CGFloat
  ) -> CGFloat {
    min((corner * curved).rounded(.up), height / sides)
  }

  static func outline(
    _ box: CGRect,
    _ corner: CGFloat
  ) -> CGPath {
    RoundedRectangle(cornerRadius: corner, style: .continuous).path(in: box).cgPath
  }

  static func picture(
    corner: CGFloat,
    extent: CGFloat
  ) -> UIImage {
    let held = reach + extent
    let side = held * sides + 1
    let size = CGSize(width: side, height: side)
    let box = CGRect(origin: .zero, size: size).insetBy(dx: reach, dy: reach)
    let picture = UIGraphicsImageRenderer(size: size)
      .image { drawing in
        let context = drawing.cgContext
        context.addRect(CGRect(origin: .zero, size: size))
        context.addPath(outline(box.insetBy(dx: tuck, dy: tuck), max(0, corner - tuck)))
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
    let away = box.maxX + reach
    context.saveGState()
    context.setShadow(
      offset: CGSize(width: -away, height: cast.drop),
      blur: cast.blur,
      color: UIColor.black.withAlphaComponent(cast.share).cgColor
    )
    context.setFillColor(UIColor.black.cgColor)
    let spread = box.insetBy(dx: -cast.spread, dy: -cast.spread)
    context.addPath(outline(spread.offsetBy(dx: away, dy: 0), corner))
    context.fillPath()
    context.restoreGState()
  }
}
