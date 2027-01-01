import SwiftUI

struct PartButton: View {
  let button: ActionButton
  let press: () -> Void
  @Environment(Look.self) private var look

  var body: some View {
    shaped
      .buttonBorderShape(.capsule)
      .disabled(!button.enabled)
      .accessibilityIdentifier(button.id)
  }

  @ViewBuilder private var shaped: some View {
    switch button.role {
    case .main:
      pressable.buttonStyle(.glassProminent).tint(look.accent)
    case .plain, .cancel, .dangerous:
      pressable.buttonStyle(.glass)
    }
  }

  private var pressable: some View {
    Button(action: press) {
      Text(button.title).lineLimit(1).foregroundStyle(look.words(on: button))
    }
  }
}
