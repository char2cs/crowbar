import SwiftUI

struct ColorParts: View {
  let colors: ThemeColors
  let say: Message.Say

  var body: some View {
    VStack(spacing: Spacing.medium) {
      DotField(colors: colors, say: say)
      SwatchRow(colors: colors, say: say)
      dials
    }
  }

  private var dials: some View {
    HStack(spacing: Spacing.medium) {
      StrengthWave(colors: colors, say: say)
      TextureKnob(colors: colors, say: say)
    }
  }
}
