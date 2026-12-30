import SwiftUI

struct WavePath: Shape {
  private static let crest: CGFloat = 35.9
  private static let waves = 0..<12
  private static let pair = 2
  private static let near: CGFloat = 0.333
  private static let far: CGFloat = 0.667

  var height: Double

  var animatableData: Double {
    get { height }
    set { height = newValue }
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
    let bend = Self.crest * height
    let crest = wave.isMultiple(of: Self.pair) ? rect.midY - bend : rect.midY + bend
    path.addCurve(
      to: CGPoint(x: start + width, y: rect.midY),
      control1: CGPoint(x: start + width * Self.near, y: crest),
      control2: CGPoint(x: start + width * Self.far, y: crest)
    )
  }
}
