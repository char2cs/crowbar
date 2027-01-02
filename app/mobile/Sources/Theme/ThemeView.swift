import SwiftUI

struct ThemeView: View {
  let theme: ThemeContent
  let say: Message.Say
  let close: () -> Void
  @Environment(Look.self) private var look

  var body: some View {
    NavigationStack { page }
  }

  private var page: some View {
    ScrollView { parts }
      .scrollBounceBehavior(.basedOnSize)
      .background(look.surface.ignoresSafeArea())
      .crowbarUI()
      .modifier(SheetTop(title: theme.title, close: close))
  }

  private var parts: some View {
    ZStack(alignment: .top) {
      theme.colors.map { ColorParts(colors: $0, say: say) }
      SchemeButtons(scheme: theme.scheme, say: say)
    }
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.xwide)
  }
}
