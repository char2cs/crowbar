import SwiftUI

struct SegmentedControl: View {
  let setting: ChoiceSetting
  let say: Message.Say

  var body: some View {
    Picker(setting.label, selection: chosen) {
      ForEach(setting.choices) { Text($0.title).tag(Optional($0.id)) }
    }
    .pickerStyle(.segmented)
    .accessibilityIdentifier(setting.id)
  }

  private var chosen: Binding<String?> {
    Binding(get: { setting.chosen }, set: { setting.choose($0).map(say) })
  }
}
