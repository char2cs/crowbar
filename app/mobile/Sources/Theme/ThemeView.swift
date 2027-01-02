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
    ZStack(alignment: .top) {
      theme.colors.map { ColorParts(colors: $0, say: say) }
      SchemeButtons(scheme: theme.scheme, say: say)
    }
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.xwide)
  }
}
