import SwiftUI

struct TextureKnob: View {
  let colors: ThemeColors
  let say: Message.Say
  @Environment(Look.self) private var look
  @State private var grip = Grip<TextureTurn>()
  @GestureState private var isDown = false

  var body: some View {
    VStack(spacing: Spacing.tight) {
      TextureRing(hand: TextureHand(amount: colors.depth))
        .contentShape(.circle)
        .gesture(drag)
        .onChange(of: isDown) { if !isDown { cancel() } }
      Text(colors.textureTitle).crowbarUI(.caption).foregroundStyle(look.quiet).fixedSize()
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel("Texture")
    .accessibilityValue("\(colors.textureTitle), \(colors.depth.words)")
    .accessibilityIdentifier("texture")
    .accessibilityAddTraits(.isButton)
    .accessibilityAction { next() }
    .accessibilityAdjustableAction { direction in
      say(.setDepth(depth: colors.depth.stepped(direction), phase: .ended))
    }
  }

  private var drag: some Gesture {
    DragGesture(minimumDistance: 0)
      .updating($isDown) { _, isDown, _ in isDown = true }
      .onChanged { drag in
        guard grip.part != nil || !TextureTurn.isTap(drag.translation) else { return }
        let phase = grip.move(TextureTurn(start: colors.depth))
        guard let phase, let held = grip.part else { return }
        say(.setDepth(depth: held.value(after: drag.translation), phase: phase))
      }
      .onEnded { drag in
        guard let held = grip.end() else { return next() }
        say(.setDepth(depth: held.value(after: drag.translation), phase: .ended))
      }
  }

  private var cancel: () -> Void {
    {
      if grip.end() != nil { say(.setDepth(depth: colors.depth.value, phase: .cancelled)) }
    }
  }

  private var next: () -> Void {
    { if let texture = colors.nextTexture { say(.pickTexture(texture: texture)) } }
  }
}
