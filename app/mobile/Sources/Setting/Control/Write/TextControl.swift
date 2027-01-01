import SwiftUI

struct TextControl: View {
  let setting: TextSetting
  @State private var draft = Draft()

  var body: some View {
    WrittenField(
      label: setting.label,
      placeholder: setting.placeholder,
      draft: draft
    )
    .accessibilityIdentifier(setting.id)
    .onChange(of: setting, initial: true) { draft.follow(.text(setting)) }
  }
}
