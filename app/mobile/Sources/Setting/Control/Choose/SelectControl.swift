import SwiftUI

struct SelectControl: View {
  let setting: ChoiceSetting
  let say: Message.Say
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    Menu {
      Picker(setting.label, selection: chosen) { choices }
    } label: {
      label
    }
    .buttonStyle(.plain)
    .accessibilityLabel(setting.label)
    .accessibilityValue(setting.title)
    .accessibilityIdentifier(setting.id)
  }

  private var choices: some View {
    ForEach(setting.choices) { ChoiceLabel(choice: $0).tag(Optional($0.id)) }
  }

  private var label: some View {
    HStack(spacing: Spacing.small) {
      Text(setting.title).crowbarUI(.subheadline).lineLimit(textSize.isAccessibilitySize ? nil : 1)
      SymbolView(.own(.caretDown), side: SymbolSize.small)
    }
    .padding(.horizontal, Spacing.medium)
    .frame(minHeight: Metric.tapTarget)
    .background(look.surface, in: .capsule)
  }

  private var chosen: Binding<String?> {
    Binding(get: { setting.chosen }, set: { setting.choose($0).map(say) })
  }
}
