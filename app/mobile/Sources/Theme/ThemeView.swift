import SwiftUI

struct ThemeView: View {
  let theme: ThemeContent
  let say: Message.Say
  let close: () -> Void
  @Environment(Look.self) private var look

  var body: some View {
    VStack(spacing: 0) {
      SheetBar(title: theme.title, close: close)
      ScrollView { parts }.scrollBounceBehavior(.basedOnSize)
    }
    .background(look.surface.ignoresSafeArea())
    .crowbarUI()
  }

  private var parts: some View {
    ZStack(alignment: .top) {
      theme.colors.map { ColorParts(colors: $0, say: say) }
      SchemeButtons(scheme: theme.scheme, say: say)
    }
    .frame(maxWidth: .infinity)
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.xwide)
  }
}
