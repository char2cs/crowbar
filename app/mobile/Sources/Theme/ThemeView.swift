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
    ScrollView { ThemeParts(theme: theme, say: say) }
      .scrollBounceBehavior(.basedOnSize)
      .background(look.surface.ignoresSafeArea())
      .crowbarUI()
      .modifier(SheetTop(title: theme.title, close: close))
  }
}
