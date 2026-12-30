import SwiftUI

struct EffortControl: View {
  let levels: [Choice]
  let chosen: String?
  let pick: (String) -> Void
  @Environment(\.layoutDirection) private var direction
  @ScaledMetric private var height = Metric.controlHeight
  @GestureState private var touched: Int?

  private var dial: EffortDial { EffortDial(levels: levels.map(\.id), chosen: chosen) }

  var body: some View {
    GeometryReader { track in
      EffortBar(levels: levels, dial: dial, lit: touched ?? dial.place, width: track.size.width)
        .contentShape(.rect)
        .gesture(drag(track.size.width))
    }
    .frame(height: height)
    .sensoryFeedback(.selection, trigger: touched) { $1 != nil }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel("Effort")
    .accessibilityValue(levels.first { $0.id == chosen }?.title ?? "")
    .accessibilityIdentifier("effort")
    .accessibilityAdjustableAction { choose(dial.level(steps: $0 == .increment ? 1 : -1)) }
  }

  private var choose: (String?) -> Void { { if let level = $0 { pick(level) } } }

  private var place: (DragGesture.Value, CGFloat) -> Int {
    { drag, width in
      let position = drag.location.x
      return dial.place(at: direction == .rightToLeft ? width - position : position, of: width)
    }
  }

  private var drag: (CGFloat) -> AnyGesture<DragGesture.Value> {
    { width in
      let slide = DragGesture(minimumDistance: 0)
        .updating($touched) { drag, touched, _ in touched = place(drag, width) }
        .onEnded { choose(dial.level(at: place($0, width))) }
      return AnyGesture(slide)
    }
  }
}
