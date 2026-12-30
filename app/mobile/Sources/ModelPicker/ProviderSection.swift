import SwiftUI

struct ProviderSection: View {
  let provider: ModelProvider
  let chosen: String?
  let say: Message.Say

  var body: some View {
    Section {
      ChoiceRows(choices: provider.models, chosen: chosen, choose: pick)
    } header: {
      heading
    }
  }

  private var pick: (String) -> Void {
    { say(.pickModel(provider: provider.id, model: $0)) }
  }

  private var heading: some View {
    HStack(spacing: Spacing.small) {
      provider.icon.map { SymbolView($0) }
      SheetHeading(title: provider.title)
    }
  }
}
