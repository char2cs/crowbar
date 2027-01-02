import CoreGraphics

struct DotGrid {
  private static let reach: CGFloat = 32

  let size: CGSize

  private var room: CGRect {
    let whole = CGRect(origin: .zero, size: size)
    return whole.insetBy(
      dx: min(DotMark.reach, whole.midX),
      dy: min(DotMark.reach, whole.midY)
    )
  }

  func point(_ spot: Spot) -> CGPoint {
    CGPoint(
      x: room.minX + spot.across * room.width,
      y: room.minY + spot.down * room.height
    )
  }

  func spot(_ point: CGPoint) -> Spot {
    Spot(
      CGPoint(
        x: Self.share(point.x - room.minX, room.width),
        y: Self.share(point.y - room.minY, room.height)
      )
    )
  }

  func dot(
    at place: CGPoint,
    among dots: [ThemeDot]
  ) -> Int? {
    guard !dots.isEmpty else { return nil }
    let touched = dots.firstIndex { dot in
      let middle = point(dot.place)
      return hypot(middle.x - place.x, middle.y - place.y) < Self.reach
    }
    return touched ?? 0
  }

  private static func share(
    _ place: CGFloat,
    _ whole: CGFloat
  ) -> CGFloat {
    whole > 0 ? min(1, max(0, place / whole)) : 0
  }
}
