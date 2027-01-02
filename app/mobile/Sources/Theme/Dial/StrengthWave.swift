import SwiftUI

struct StrengthWave: View {
  private static let height: CGFloat = 64

  let colors: ThemeColors
  let say: Message.Say
  @State private var grip = Grip<ThemeAmount>()
  @GestureState private var isDown = false

  private var share: Double { colors.strength.share }

  var body: some View {
    GeometryReader { area in
      let rail = StrengthRail(width: area.size.width)
      parts(rail)
        .frame(maxHeight: .infinity)
        .contentShape(.rect)
        .gesture(drag(rail))
        .onChange(of: isDown) { if !isDown { cancel() } }
    }
    .frame(height: Self.height)
    .environment(\.layoutDirection, .leftToRight)
    .accessibilityElement(children: .ignore)
    .accessibilityLabel("Colour strength")
    .accessibilityValue(colors.strength.words)
    .accessibilityIdentifier("strength")
    .accessibilityAdjustableAction {
      say(.setStrength(strength: colors.strength.stepped($0), phase: .ended))
    }
  }

  private var parts: (StrengthRail) -> StrengthLine {
    { StrengthLine(share: share, rail: $0) }
  }

  private var tell: (Double, Phase) -> Void {
    { value, phase in say(.setStrength(strength: value, phase: phase)) }
  }

  private var cancel: () -> Void {
    { if grip.end() != nil { tell(colors.strength.value, .cancelled) } }
  }

  private var move: (Double) -> Void {
    { value in if let phase = grip.move(colors.strength) { tell(value, phase) } }
  }

  private var end: (Double) -> Void {
    { value in if grip.end() != nil { tell(value, .ended) } }
  }

  private var value: (StrengthRail, CGPoint) -> Double {
    { rail, place in colors.strength.value(at: rail.share(at: place.x)) }
  }

  private var drag: (StrengthRail) -> AnyGesture<DragGesture.Value> {
    { rail in
      let slide = DragGesture(minimumDistance: 0)
        .updating($isDown) { _, isDown, _ in isDown = true }
        .onChanged { move(value(rail, $0.location)) }
        .onEnded { end(value(rail, $0.location)) }
      return AnyGesture(slide)
    }
  }
}
