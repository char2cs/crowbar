import SwiftUI

struct SwatchRow: View {
  let theme: ThemeContent
  let say: Message.Say

  var body: some View {
    HStack(spacing: 0) {
      StepButton(step: .previousSwatches, steps: theme.steps, say: say)
      swatches
      StepButton(step: .nextSwatches, steps: theme.steps, say: say)
    }
    .environment(\.layoutDirection, .leftToRight)
  }

  private var swatches: some View {
    ForEach(Array(theme.swatches.enumerated()), id: \.offset) { place, tint in
      SwatchButton(tint: tint, place: place, say: say)
    }
  }
}
