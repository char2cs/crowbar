import SwiftUI

struct DotField: View {
  private static let shape: CGFloat = 1.12
  private static let corner: CGFloat = 22
  private static let steps: [ThemeStep] = [.addDot, .removeDot, .nextHarmony]

  let theme: ThemeContent
  let say: Message.Say
  @Environment(Look.self) private var look
  @State private var held: Int?

  var body: some View {
    GeometryReader { area in
      let grid = DotGrid(size: area.size)
      Dots(dots: theme.dots, grid: grid, held: held, say: say)
        .contentShape(.rect)
        .gesture(drag(grid))
    }
    .aspectRatio(Self.shape, contentMode: .fit)
    .background(look.raised, in: .rect(cornerRadius: Self.corner))
    .clipShape(.rect(cornerRadius: Self.corner))
    .overlay(alignment: .top) { SchemeButtons(scheme: theme.scheme, say: say) }
    .overlay(alignment: .bottom) { steps }
    .environment(\.layoutDirection, .leftToRight)
  }

  private var steps: some View {
    HStack(spacing: Spacing.roomy) {
      ForEach(Self.steps, id: \.self) { StepButton(step: $0, steps: theme.steps, say: say) }
    }
  }

  private var touched: (DotGrid, CGPoint) -> Int? {
    { grid, place in grid.dot(at: place, among: theme.dots) }
  }

  private var move: (Int?, Spot) -> Void {
    { dot, spot in
      guard let dot else { return }
      say(.moveDot(dot: dot, place: spot, phase: held == nil ? .began : .moved))
      held = dot
    }
  }

  private var end: (Spot) -> Void {
    { spot in
      guard let dot = held else { return }
      held = nil
      say(.moveDot(dot: dot, place: spot, phase: .ended))
    }
  }

  private var drag: (DotGrid) -> AnyGesture<DragGesture.Value> {
    { grid in
      let pull = DragGesture(minimumDistance: 0)
        .onChanged { move(held ?? touched(grid, $0.startLocation), grid.spot($0.location)) }
        .onEnded { end(grid.spot($0.location)) }
      return AnyGesture(pull)
    }
  }
}
