import SwiftUI

struct PathReader {
  private enum Size {
    static let point = 2
    static let bend = 4
    static let curve = 6
    static let arc = 7
  }

  private struct Command {
    let count: Int
    let draw: @Sendable (inout PathReader, [Double]) -> Void
  }

  private static let ending = 2
  private static let arcEnding = 5
  private static let straight: Character = "L"

  private static let commands: [Character: Command] = [
    "M": Command(count: Size.point) { $0.move($1) },
    straight: Command(count: Size.point) { $0.line(to: $0.spot($1, 0)) },
    "H": Command(count: 1) { $0.line(to: CGPoint(x: $0.origin.x + $1[0], y: $0.now.y)) },
    "V": Command(count: 1) { $0.line(to: CGPoint(x: $0.now.x, y: $0.origin.y + $1[0])) },
    "C": Command(count: Size.curve) {
      $0.curve($0.spot($1, 0), $0.spot($1, 1), $0.spot($1, ending))
    },
    "S": Command(count: Size.bend) { $0.curve($0.mirrored, $0.spot($1, 0), $0.spot($1, 1)) },
    "Q": Command(count: Size.bend) { $0.bend($0.spot($1, 0), $0.spot($1, 1)) },
    "A": Command(count: Size.arc) { $0.arc($1) },
  ]

  private var path = Path()
  private var start = CGPoint.zero
  private var now = CGPoint.zero
  private var pull: CGPoint?
  private var origin = CGPoint.zero

  private var mirrored: CGPoint {
    guard let pull else { return now }
    return CGPoint(x: now.x + (now.x - pull.x), y: now.y + (now.y - pull.y))
  }

  static func path(_ text: String) -> Path {
    var reader = Self()
    var tokens = PathTokens(text)
    while let letter = tokens.command() { reader.follow(letter, &tokens) }
    return reader.path
  }

  private mutating func follow(
    _ letter: Character,
    _ tokens: inout PathTokens
  ) {
    let name = Character(letter.uppercased())
    guard let command = Self.commands[name] else { return close() }
    var next = command
    while let numbers = tokens.numbers(next.count, for: name) {
      origin = letter.isLowercase ? now : .zero
      next.draw(&self, numbers)
      if name == "M" { next = Self.commands[Self.straight, default: command] }
    }
  }

  private func spot(
    _ numbers: [Double],
    _ place: Int
  ) -> CGPoint {
    let first = Size.point * place
    return CGPoint(x: origin.x + numbers[first], y: origin.y + numbers[first + 1])
  }

  private mutating func move(_ numbers: [Double]) {
    start = spot(numbers, 0)
    now = start
    pull = nil
    path.move(to: start)
  }

  private mutating func line(to end: CGPoint) {
    path.addLine(to: end)
    now = end
    pull = nil
  }

  private mutating func curve(
    _ first: CGPoint,
    _ second: CGPoint,
    _ end: CGPoint
  ) {
    path.addCurve(to: end, control1: first, control2: second)
    now = end
    pull = second
  }

  private mutating func bend(
    _ control: CGPoint,
    _ end: CGPoint
  ) {
    path.addQuadCurve(to: end, control: control)
    now = end
    pull = nil
  }

  private mutating func arc(_ numbers: [Double]) {
    let ending = Array(numbers.dropFirst(Self.arcEnding))
    let end = spot(ending, 0)
    guard let arc = SymbolArc(numbers, from: now, to: end) else { return line(to: end) }
    for piece in arc.pieces { curve(piece.first, piece.second, piece.end) }
    pull = nil
  }

  private mutating func close() {
    path.closeSubpath()
    now = start
    pull = nil
  }
}
