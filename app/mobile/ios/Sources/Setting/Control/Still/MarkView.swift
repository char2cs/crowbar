import SwiftUI

struct MarkView: View {
  private static let line: CGFloat = 1.5

  let setting: MarkSetting
  @Environment(Look.self) private var look

  var body: some View {
    Circle()
      .strokeBorder(setting.isOn ? Color.green : look.quiet, lineWidth: Self.line)
      .background(setting.isOn ? Color.green : .clear, in: .circle)
      .frame(width: Metric.statusDot, height: Metric.statusDot)
      .accessibilityElement()
      .accessibilityLabel(setting.label)
      .accessibilityValue(setting.isOn ? "Yes" : "No")
  }
}
