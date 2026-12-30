import SwiftUI

struct TextControl: View {
  let setting: TextSetting
  let say: Message.Say

  var body: some View {
    WrittenField(
      label: setting.label,
      text: setting.text,
      placeholder: setting.placeholder
    ) {
      say(.set(id: setting.id, value: .text($0)))
    }
    .accessibilityIdentifier(setting.id)
  }
}
