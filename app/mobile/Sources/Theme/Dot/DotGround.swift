import SwiftUI

struct DotGround: View {
  private static let gap: CGFloat = 9
  private static let size: CGFloat = 2.8
  private static let ink = 0.35

  @Environment(Look.self) private var look

  var body: some View {
    Canvas { context, size in
      context.fill(ground(size), with: .color(look.quiet.opacity(Self.ink)))
    }
    .accessibilityHidden(true)
  }

  private var ground: (CGSize) -> Path {
    { size in
      let across = stride(from: Self.size, to: size.width, by: Self.gap)
      let down = stride(from: Self.size, to: size.height, by: Self.gap)
      let dot = CGSize(width: Self.size, height: Self.size)
      let places = down.flatMap { line in across.map { CGPoint(x: $0, y: line) } }
      return places.reduce(into: Path()) { $0.addEllipse(in: CGRect(origin: $1, size: dot)) }
    }
  }
}
