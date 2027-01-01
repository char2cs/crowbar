import SwiftUI

struct WavePath: Shape {
  private static let least = 8.0
  private static let growth = 9.0
  private static let reach = 0.75
  private static let waves = 0..<12
  private static let pair = 2
  private static let near: CGFloat = 0.333
  private static let far: CGFloat = 0.667

  var share: Double

  var animatableData: Double {
    get { share }
    set { share = newValue }
  }

  func path(in rect: CGRect) -> Path {
    Path { path in
      path.move(to: CGPoint(x: rect.minX, y: rect.midY))
      for wave in Self.waves { add(wave, to: &path, in: rect) }
    }
  }

  private func add(
    _ wave: Int,
    to path: inout Path,
    in rect: CGRect
  ) {
    let width = rect.width / CGFloat(Self.waves.count)
    let start = rect.minX + CGFloat(wave) * width
    let bend = (Self.least + Self.growth * share) / Self.reach
    let crest = wave.isMultiple(of: Self.pair) ? rect.midY - bend : rect.midY + bend
    path.addCurve(
      to: CGPoint(x: start + width, y: rect.midY),
      control1: CGPoint(x: start + width * Self.near, y: crest),
      control2: CGPoint(x: start + width * Self.far, y: crest)
    )
  }
}
