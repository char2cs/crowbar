import SwiftUI

struct ThemeParts: View {
  let theme: ThemeContent
  let say: Message.Say

  var body: some View {
    ZStack(alignment: .top) {
      theme.colors.map { ColorParts(colors: $0, say: say) }
      SchemeButtons(scheme: theme.scheme, say: say)
    }
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.xwide)
  }
}
