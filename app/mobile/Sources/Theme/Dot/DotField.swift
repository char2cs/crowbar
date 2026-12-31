import SwiftUI

struct DotField: View {
  private static let shape: CGFloat = 1.12
  private static let corner: CGFloat = 22
  private static let steps: [ThemeStep] = [.addDot, .removeDot, .nextHarmony]

  let theme: ThemeContent
  let say: Message.Say
  @Environment(Look.self) private var look
  @State private var grip = Grip<Int>()
  @GestureState private var isDown = false

  var body: some View {
    GeometryReader { area in
      let grid = DotGrid(size: area.size)
      Dots(dots: theme.dots, grid: grid, held: grip.part, say: say)
        .contentShape(.rect)
        .gesture(drag(grid))
        .onChange(of: isDown) { if !isDown { cancel() } }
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
      guard let phase = grip.move(dot), let held = grip.part else { return }
      say(.moveDot(dot: held, place: spot, phase: phase))
    }
  }

  private var end: (Spot) -> Void {
    { spot in
      guard let dot = grip.end() else { return }
      say(.moveDot(dot: dot, place: spot, phase: .ended))
    }
  }

  private var cancel: () -> Void {
    {
      guard let dot = grip.end(), theme.dots.indices.contains(dot) else { return }
      say(.moveDot(dot: dot, place: theme.dots[dot].place, phase: .cancelled))
    }
  }

  private var drag: (DotGrid) -> AnyGesture<DragGesture.Value> {
    { grid in
      let pull = DragGesture(minimumDistance: 0)
        .updating($isDown) { _, isDown, _ in isDown = true }
        .onChanged { move(touched(grid, $0.startLocation), grid.spot($0.location)) }
        .onEnded { end(grid.spot($0.location)) }
      return AnyGesture(pull)
    }
  }
}
