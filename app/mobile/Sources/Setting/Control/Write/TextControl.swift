import SwiftUI

struct TextControl: View {
  let setting: TextSetting

  var body: some View {
    WrittenField(
      label: setting.label,
      placeholder: setting.placeholder,
      place: .text(setting)
    )
    .accessibilityIdentifier(setting.id)
  }
}
