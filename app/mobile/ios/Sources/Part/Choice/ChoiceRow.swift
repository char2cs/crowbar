import SwiftUI

struct ChoiceRow: View {
  let choice: Choice
  let isChosen: Bool
  let choose: () -> Void

  var body: some View {
    Button(action: choose) { label }
      .buttonStyle(.plain)
      .accessibilityAddTraits(isChosen ? .isSelected : [])
      .accessibilityIdentifier(choice.id)
  }

  private var label: some View {
    HStack(spacing: RowMetrics.gap) {
      PartLabel(title: choice.title, detail: choice.detail, icon: choice.icon)
      if isChosen { SymbolView(.named("Check")) }
    }
    .contentShape(.rect)
  }
}
