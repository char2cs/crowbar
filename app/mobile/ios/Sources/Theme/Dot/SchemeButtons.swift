import SwiftUI

struct SchemeButtons: View {
  private static let shown: [Scheme] = [.auto, .light, .dark]

  let scheme: Scheme
  let say: Message.Say
  @Environment(Look.self) private var look

  var body: some View {
    HStack(spacing: Spacing.roomy) { buttons }
      .padding(.top, Spacing.small)
  }

  private var buttons: some View {
    ForEach(Self.shown) { shown in
      SymbolButton(symbol: shown.icon, side: SymbolSize.large) { say(.pickScheme(scheme: shown)) }
        .background(shown == scheme ? look.surface : .clear, in: .circle)
        .accessibilityLabel(shown.title)
        .accessibilityAddTraits(shown == scheme ? .isSelected : [])
    }
  }
}
