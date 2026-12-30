import SwiftUI

struct NumberControl: View {
  private static let width: CGFloat = 34

  let setting: NumberSetting
  let say: Message.Say
  @Environment(Look.self) private var look

  var body: some View {
    HStack(spacing: 0) {
      NumberStep(icon: .named("Minus"), message: setting.less, say: say)
      Text(setting.words)
        .crowbarUI(.subheadline, weight: .medium)
        .monospacedDigit()
        .frame(minWidth: Self.width)
      NumberStep(icon: .named("Plus"), message: setting.more, say: say)
    }
    .background(look.surface, in: .capsule)
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(setting.label)
    .accessibilityValue(setting.words)
    .accessibilityIdentifier(setting.id)
    .accessibilityAdjustableAction { ($0 == .increment ? setting.more : setting.less).map(say) }
  }
}
