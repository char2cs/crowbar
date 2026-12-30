import SwiftUI

struct StrengthWave: View {
  private static let height: CGFloat = 64

  let theme: ThemeContent
  let say: Message.Say
  @State private var dragging = false

  private var share: Double { theme.strength.share }

  var body: some View {
    GeometryReader { area in
      let rail = StrengthRail(width: area.size.width)
      parts(rail)
        .frame(maxHeight: .infinity)
        .contentShape(.rect)
        .gesture(drag(rail))
    }
    .frame(height: Self.height)
    .environment(\.layoutDirection, .leftToRight)
    .accessibilityElement(children: .ignore)
    .accessibilityLabel("Colour strength")
    .accessibilityValue(theme.strength.words)
    .accessibilityIdentifier("strength")
    .accessibilityAdjustableAction {
      say(.setStrength(strength: theme.strength.stepped($0), phase: .ended))
    }
  }

  private var parts: (StrengthRail) -> StrengthLine {
    { StrengthLine(share: share, rail: $0) }
  }

  private var tell: (Double, Phase) -> Void {
    { share, phase in
      dragging = phase != .ended
      say(.setStrength(strength: theme.strength.value(at: share), phase: phase))
    }
  }

  private var drag: (StrengthRail) -> AnyGesture<DragGesture.Value> {
    { rail in
      let slide = DragGesture(minimumDistance: 0)
        .onChanged { tell(rail.share(at: $0.location.x), dragging ? .moved : .began) }
        .onEnded { tell(rail.share(at: $0.location.x), .ended) }
      return AnyGesture(slide)
    }
  }
}
