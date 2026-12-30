import SwiftUI

struct SwitchControl: View {
  let setting: SwitchSetting
  let say: Message.Say

  var body: some View {
    Toggle(
      setting.label,
      isOn: Binding(
        get: { setting.isOn },
        set: { say(.set(id: setting.id, value: .toggle($0))) }
      )
    )
    .labelsHidden()
    .disabled(!setting.enabled)
    .accessibilityLabel(setting.label)
    .accessibilityIdentifier(setting.id)
  }
}
