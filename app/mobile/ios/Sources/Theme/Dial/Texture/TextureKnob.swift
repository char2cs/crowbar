import SwiftUI

struct TextureKnob: View {
  let theme: ThemeContent
  let say: Message.Say
  @Environment(Look.self) private var look
  @State private var turn: TextureTurn?

  var body: some View {
    VStack(spacing: Spacing.tight) {
      TextureRing(hand: TextureHand(amount: theme.depth))
        .contentShape(.circle)
        .gesture(drag)
      Text(theme.textureTitle).crowbarUI(.caption).foregroundStyle(look.quiet)
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel("Texture")
    .accessibilityValue("\(theme.textureTitle), \(theme.depth.words)")
    .accessibilityIdentifier("texture")
    .accessibilityAddTraits(.isButton)
    .accessibilityAction { next() }
    .accessibilityAdjustableAction { direction in
      say(.setDepth(depth: theme.depth.stepped(direction), phase: .ended))
    }
  }

  private var drag: some Gesture {
    DragGesture(minimumDistance: 0)
      .onChanged { drag in
        guard turn != nil || !TextureTurn.isTap(drag.translation) else { return }
        let phase: Phase = turn == nil ? .began : .moved
        let held = turn ?? TextureTurn(start: theme.depth)
        turn = held
        say(.setDepth(depth: held.value(after: drag.translation), phase: phase))
      }
      .onEnded { drag in
        guard let held = turn else { return next() }
        turn = nil
        say(.setDepth(depth: held.value(after: drag.translation), phase: .ended))
      }
  }

  private var next: () -> Void {
    { if let texture = theme.nextTexture { say(.pickTexture(texture: texture)) } }
  }
}
