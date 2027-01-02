import SwiftUI

struct ThemeView: View {
  let theme: ThemeContent
  let say: Message.Say
  let close: () -> Void

  var body: some View {
    NavigationStack { page }
  }

  private var page: some View {
    ScrollView { parts }
      .scrollBounceBehavior(.basedOnSize)
      .containerBackground(.clear, for: .navigation)
      .crowbarUI()
      .modifier(SheetTop(title: theme.title, close: close))
  }

  private var parts: some View {
    VStack(spacing: Spacing.medium) {
      DotField(theme: theme, say: say)
      SwatchRow(theme: theme, say: say)
      dials
    }
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.xwide)
  }

  private var dials: some View {
    HStack(spacing: Spacing.medium) {
      StrengthWave(theme: theme, say: say)
      TextureKnob(theme: theme, say: say)
    }
  }
}
