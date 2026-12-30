import SwiftUI

struct SwatchButton: View {
  private static let side: CGFloat = 29

  let tint: Tint
  let place: Int
  let say: Message.Say

  var body: some View {
    Button(action: choose) { swatch }
      .buttonStyle(.plain)
      .accessibilityLabel("Colour \(place + 1)")
      .accessibilityIdentifier("swatch-\(place)")
  }

  private var choose: () -> Void { { say(.pickSwatch(swatch: place)) } }

  private var swatch: some View {
    Circle()
      .fill(tint.color)
      .strokeBorder(.primary.opacity(Metric.hairline), lineWidth: 1)
      .frame(maxWidth: Self.side)
      .frame(maxWidth: .infinity, minHeight: Metric.tapTarget)
      .contentShape(.rect)
  }
}
