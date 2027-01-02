import SwiftUI

struct SwatchRow: View {
  let colors: ThemeColors
  let say: Message.Say

  var body: some View {
    HStack(spacing: 0) {
      StepButton(step: .previousSwatches, steps: colors.steps, say: say)
      swatches
      StepButton(step: .nextSwatches, steps: colors.steps, say: say)
    }
    .environment(\.layoutDirection, .leftToRight)
  }

  private var swatches: some View {
    ForEach(Array(colors.swatches.enumerated()), id: \.offset) { place, tint in
      SwatchButton(tint: tint, place: place, say: say)
    }
  }
}
