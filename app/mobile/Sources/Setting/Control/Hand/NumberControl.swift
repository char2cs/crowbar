import SwiftUI

struct NumberControl: View {
  private static let width: CGFloat = 34

  let setting: NumberSetting
  let say: Message.Say
  @Environment(Look.self) private var look

  private var lower: String { "Lower \(setting.label)" }
  private var higher: String { "Raise \(setting.label)" }

  var body: some View {
    HStack(spacing: 0) {
      NumberStep(icon: .own(.minus), label: lower, message: setting.less, say: say)
      Text(setting.words)
        .crowbarUI(.subheadline, weight: .medium)
        .monospacedDigit()
        .frame(minWidth: Self.width)
      NumberStep(icon: .own(.plus), label: higher, message: setting.more, say: say)
    }
    .background(look.surface, in: .capsule)
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(setting.label)
    .accessibilityValue(setting.words)
    .accessibilityIdentifier(setting.id)
    .accessibilityAdjustableAction { ($0 == .increment ? setting.more : setting.less).map(say) }
  }
}
