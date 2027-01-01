import SwiftUI

struct SchemeCards: View {
  let schemes: [Scheme]
  let setting: ChoiceSetting
  let say: Message.Say

  var body: some View {
    GrowingStack(spacing: Spacing.medium) { cards }
      .accessibilityElement(children: .contain)
      .accessibilityLabel(setting.label)
      .accessibilityIdentifier(setting.id)
  }

  private var cards: some View {
    ForEach(schemes) { scheme in
      SchemeCard(
        scheme: scheme,
        isChosen: scheme.rawValue == setting.chosen,
        choose: choose(scheme)
      )
    }
  }

  private var choose: (Scheme) -> () -> Void {
    { scheme in { setting.choose(scheme.rawValue).map(say) } }
  }
}
