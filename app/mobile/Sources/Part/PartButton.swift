import SwiftUI

struct PartButton: View {
  let button: ActionButton
  let press: () -> Void
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    shaped
      .buttonBorderShape(shape)
      .disabled(!button.enabled)
      .accessibilityIdentifier(button.id)
  }

  private var shape: ButtonBorderShape {
    textSize.isAccessibilitySize ? .roundedRectangle(radius: Metric.largeButtonCorner) : .capsule
  }

  @ViewBuilder private var shaped: some View {
    switch PartGround(at: textSize) {
    case .glass: glass
    case .flat: flat
    }
  }

  @ViewBuilder private var glass: some View {
    switch button.role {
    case .main:
      pressable.buttonStyle(.glassProminent).tint(look.accent)
    case .plain, .cancel, .dangerous:
      pressable.buttonStyle(.glass)
    }
  }

  @ViewBuilder private var flat: some View {
    switch button.role {
    case .main:
      pressable.buttonStyle(.borderedProminent).tint(look.accent)
    case .plain, .cancel, .dangerous:
      pressable.buttonStyle(.bordered).tint(look.text)
    }
  }

  private var pressable: some View {
    Button(action: press) {
      Text(button.title)
        .lineLimit(textSize.isAccessibilitySize ? nil : 1)
        .multilineTextAlignment(.center)
        .fixedSize(horizontal: false, vertical: textSize.isAccessibilitySize)
        .foregroundStyle(look.words(on: button))
    }
  }
}
