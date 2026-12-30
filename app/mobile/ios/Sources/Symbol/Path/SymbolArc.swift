import CoreGraphics
import Foundation

struct SymbolArc {
  struct Piece {
    let first: CGPoint
    let second: CGPoint
    let end: CGPoint
  }

  private enum Place {
    static let tilt = 2
    static let large = 3
    static let sweep = 4
  }

  private static let half = 0.5
  private static let handle = 1.333_333_333_333_333_3
  private static let quarterTurn = 4.0
  private static let near = 1e-9
  private static let straight = 180.0

  let pieces: [Piece]

  init?(
    _ numbers: [Double],
    from start: CGPoint,
    to end: CGPoint
  ) {
    let (wide, high) = (abs(numbers[0]), abs(numbers[1]))
    guard start != end, wide > 0, high > 0 else { return nil }
    let tilt = numbers[Place.tilt] * .pi / Self.straight
    let round = CGAffineTransform(rotationAngle: tilt).scaledBy(x: wide, y: high)
    let flat = round.inverted()
    let (first, last) = (start.applying(flat), end.applying(flat))
    let stretch = max(1, hypot(last.x - first.x, last.y - first.y) * Self.half)
    let turn = UnitTurn(
      from: CGPoint(x: first.x / stretch, y: first.y / stretch),
      to: CGPoint(x: last.x / stretch, y: last.y / stretch),
      arc: numbers[Place.large] == 0 ? .small : .large,
      way: numbers[Place.sweep] == 0 ? .back : .forth
    )
    let back = round.scaledBy(x: stretch, y: stretch)
    pieces = Self.pieces(turn)
      .map {
        Piece(
          first: $0.first.applying(back),
          second: $0.second.applying(back),
          end: $0.end.applying(back)
        )
      }
  }

  private static func pieces(_ turn: UnitTurn) -> [Piece] {
    let quarters = abs(turn.sweep) / (.pi * half)
    let count = max(1, Int((quarters - near).rounded(.up)))
    let step = turn.sweep / Double(count)
    return (0..<count).map { piece(of: turn, from: turn.start + Double($0) * step, step: step) }
  }

  private static func piece(
    of turn: UnitTurn,
    from angle: Double,
    step: Double
  ) -> Piece {
    let pull = handle * tan(step / quarterTurn)
    let last = angle + step
    return Piece(
      first: turn.point(at: angle, pulled: pull),
      second: turn.point(at: last, pulled: -pull),
      end: turn.point(at: last, pulled: 0)
    )
  }
}
